package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type employeeCompact struct {
	ID        uuid.UUID `json:"id"`
	FullName  string    `json:"full_name"`
	Email     *string   `json:"email"`
	Department *string  `json:"department"`
}

type equipmentListItem struct {
	ID               uuid.UUID         `json:"id"`
	InventoryNumber string            `json:"inventory_number"`
	Name             string            `json:"name"`
	Category         *string           `json:"category"`
	Status           string            `json:"status"`
	SerialNumber     *string           `json:"serial_number"`
	Notes            *string           `json:"notes"`
	CurrentEmployee  *employeeCompact `json:"current_employee"`
	UpdatedAt        string            `json:"updated_at"`
}

type equipmentCreateRequest struct {
	InventoryNumber string  `json:"inventory_number"`
	Name             string  `json:"name"`
	Category         *string `json:"category"`
	Status           *string `json:"status"`
	SerialNumber     *string `json:"serial_number"`
	Notes            *string `json:"notes"`
}

type equipmentPatchRequest struct {
	InventoryNumber *string `json:"inventory_number,omitempty"`
	Name             *string `json:"name,omitempty"`
	Category         *string `json:"category,omitempty"`
	SerialNumber     *string `json:"serial_number,omitempty"`
	Notes            *string `json:"notes,omitempty"`
	// статус не меняем через PATCH (используйте /events)
	Status *string `json:"status,omitempty"`
}

type equipmentEventCreateRequest struct {
	EventType   string     `json:"event_type"`
	EmployeeID  *uuid.UUID `json:"employee_id"`
	PerformedBy string     `json:"performed_by"`
	Comment      *string    `json:"comment"`
	OccurredAt  *time.Time `json:"occurred_at"`
}

type equipmentEventItem struct {
	ID           uuid.UUID `json:"id"`
	EventType    string    `json:"event_type"`
	OccurredAt   string    `json:"occurred_at"`
	PerformedBy  string    `json:"performed_by"`
	Comment      *string   `json:"comment"`
	Employee     *employeeCompact `json:"employee"`
}

func registerEquipmentRoutes(r chi.Router, pool *pgxpool.Pool) {
	r.Get("/equipment", func(w http.ResponseWriter, req *http.Request) {
		handleEquipmentList(w, req, pool)
	})
	r.Post("/equipment", func(w http.ResponseWriter, req *http.Request) {
		handleEquipmentCreate(w, req, pool)
	})
	r.Get("/equipment/{id}", func(w http.ResponseWriter, req *http.Request) {
		handleEquipmentGet(w, req, pool)
	})
	r.Patch("/equipment/{id}", func(w http.ResponseWriter, req *http.Request) {
		handleEquipmentPatch(w, req, pool)
	})
	r.Post("/equipment/{id}/events", func(w http.ResponseWriter, req *http.Request) {
		handleEquipmentCreateEvent(w, req, pool)
	})
	r.Get("/equipment/{id}/events", func(w http.ResponseWriter, req *http.Request) {
		handleEquipmentListEvents(w, req, pool)
	})
}

func handleEquipmentList(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	q := req.URL.Query().Get("q")
	status := req.URL.Query().Get("status")
	category := req.URL.Query().Get("category")

	var statusParam any
	if status != "" {
		statusParam = status
	} else {
		statusParam = nil
	}

	var categoryParam any
	if category != "" {
		categoryParam = category
	} else {
		categoryParam = nil
	}

	rows, err := pool.Query(req.Context(), `
		SELECT
		  eq.id,
		  eq.inventory_number,
		  eq.name,
		  eq.category,
		  eq.status,
		  eq.serial_number,
		  eq.notes,
		  eq.updated_at,
		  last.employee_id::text,
		  emp.full_name,
		  emp.email,
		  emp.department
		FROM equipment eq
		LEFT JOIN LATERAL (
		  SELECT employee_id
		  FROM assignment_events
		  WHERE equipment_id = eq.id
		  ORDER BY occurred_at DESC, id DESC
		  LIMIT 1
		) last ON true
		LEFT JOIN employees emp
		  ON emp.id = last.employee_id
		WHERE
		  ($1::text IS NULL OR eq.status = $1)
		  AND ($2::text IS NULL OR eq.category = $2)
		  AND ($3 = '' OR eq.inventory_number ILIKE '%' || $3 || '%' OR eq.name ILIKE '%' || $3 || '%')
		ORDER BY eq.created_at DESC
		LIMIT 200
	`, statusParam, categoryParam, q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	defer rows.Close()

	items := make([]equipmentListItem, 0)
	for rows.Next() {
		var id uuid.UUID
		var invNum string
		var name string
		var cat sql.NullString
		var st string
		var serial sql.NullString
		var notes sql.NullString
		var updatedAt time.Time
	var empIDText sql.NullString
		var fullName sql.NullString
		var email sql.NullString
		var dept sql.NullString

		if err := rows.Scan(&id, &invNum, &name, &cat, &st, &serial, &notes, &updatedAt, &empIDText, &fullName, &email, &dept); err != nil {
			writeError(w, http.StatusInternalServerError, "db_error", err.Error())
			return
		}

		var catPtr *string
		if cat.Valid {
			v := cat.String
			catPtr = &v
		}
		var serialPtr *string
		if serial.Valid {
			v := serial.String
			serialPtr = &v
		}
		var notesPtr *string
		if notes.Valid {
			v := notes.String
			notesPtr = &v
		}

		var currentEmp *employeeCompact
		// Т.к. employee_id может быть NULL для return/write_off, то full_name тоже будет NULL.
		if fullName.Valid && empIDText.Valid {
			parsedID, parseErr := uuid.Parse(empIDText.String)
			if parseErr == nil {
			emailPtr := (*string)(nil)
			if email.Valid {
				v := email.String
				emailPtr = &v
			}
			deptPtr := (*string)(nil)
			if dept.Valid {
				v := dept.String
				deptPtr = &v
			}
			currentEmp = &employeeCompact{
				ID:          parsedID,
				FullName:    fullName.String,
				Email:       emailPtr,
				Department:  deptPtr,
			}
			}
		}

		items = append(items, equipmentListItem{
			ID:                id,
			InventoryNumber:  invNum,
			Name:              name,
			Category:          catPtr,
			Status:            st,
			SerialNumber:     serialPtr,
			Notes:             notesPtr,
			CurrentEmployee:  currentEmp,
			UpdatedAt:        updatedAt.Format(timeRFC3339()),
		})
	}
	if rows.Err() != nil {
		writeError(w, http.StatusInternalServerError, "db_error", rows.Err().Error())
		return
	}

	_ = jsonWrite(w, http.StatusOK, map[string]any{"items": items})
}

func handleEquipmentCreate(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	var body equipmentCreateRequest
	if err := readJSONBody(req, &body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if body.InventoryNumber == "" || body.Name == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "inventory_number and name are required")
		return
	}

	status := "in_stock"
	if body.Status != nil && *body.Status != "" {
		status = *body.Status
	}
	if !isValidEquipmentStatus(status) {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid status")
		return
	}

	var category any
	if body.Category != nil {
		category = *body.Category
	} else {
		category = nil
	}
	var serial any
	if body.SerialNumber != nil {
		serial = *body.SerialNumber
	} else {
		serial = nil
	}
	var notes any
	if body.Notes != nil {
		notes = *body.Notes
	} else {
		notes = nil
	}

	var createdID uuid.UUID
	var createdCategory sql.NullString
	var createdSerial sql.NullString
	var createdNotes sql.NullString
	var createdAt time.Time
	var updatedAt time.Time
	var createdStatus string
	var createdName string
	var createdInv string

	err := pool.QueryRow(req.Context(), `
		INSERT INTO equipment(inventory_number, name, category, status, serial_number, notes)
		VALUES($1, $2, $3, $4, $5, $6)
		RETURNING id, inventory_number, name, category, status, serial_number, notes, created_at, updated_at
	`, body.InventoryNumber, body.Name, category, status, serial, notes).Scan(
		&createdID, &createdInv, &createdName, &createdCategory, &createdStatus, &createdSerial, &createdNotes, &createdAt, &updatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "conflict", "inventory_number already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	var catPtr *string
	if createdCategory.Valid {
		v := createdCategory.String
		catPtr = &v
	}
	var serialPtr *string
	if createdSerial.Valid {
		v := createdSerial.String
		serialPtr = &v
	}
	var notesPtr *string
	if createdNotes.Valid {
		v := createdNotes.String
		notesPtr = &v
	}

	_ = jsonWrite(w, http.StatusCreated, map[string]any{
		"id":                createdID,
		"inventory_number": createdInv,
		"name":              createdName,
		"category":         catPtr,
		"status":            createdStatus,
		"serial_number":    serialPtr,
		"notes":             notesPtr,
		"created_at":        createdAt.Format(timeRFC3339()),
		"updated_at":        updatedAt.Format(timeRFC3339()),
	})
}

func handleEquipmentGet(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	idStr := chi.URLParam(req, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return
	}

	lastEventsLimit := queryInt(req, "events_limit", 20, 1, 50)

	var eqID uuid.UUID
	var invNum string
	var name string
	var category sql.NullString
	var status string
	var serial sql.NullString
	var notes sql.NullString
	var createdAt time.Time
	var updatedAt time.Time

	// latest event info
	var lastEmpFullName sql.NullString
	var lastEmpEmail sql.NullString
	var lastEmpDepartment sql.NullString
	var lastEmployeeIDText sql.NullString

	err = pool.QueryRow(req.Context(), `
		SELECT
		  eq.id,
		  eq.inventory_number,
		  eq.name,
		  eq.category,
		  eq.status,
		  eq.serial_number,
		  eq.notes,
		  eq.created_at,
		  eq.updated_at,
		  emp.full_name,
		  emp.email,
		  emp.department,
		  emp.id::text
		FROM equipment eq
		LEFT JOIN LATERAL (
		  SELECT event_type, employee_id
		  FROM assignment_events
		  WHERE equipment_id = eq.id
		  ORDER BY occurred_at DESC, id DESC
		  LIMIT 1
		) last ON true
		LEFT JOIN employees emp
		  ON emp.id = last.employee_id AND last.event_type = 'assign'
		WHERE eq.id=$1
	`, id).Scan(
		&eqID, &invNum, &name, &category, &status, &serial, &notes, &createdAt, &updatedAt,
		&lastEmpFullName, &lastEmpEmail, &lastEmpDepartment, &lastEmployeeIDText,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not_found", "equipment not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	var catPtr *string
	if category.Valid {
		v := category.String
		catPtr = &v
	}
	var serialPtr *string
	if serial.Valid {
		v := serial.String
		serialPtr = &v
	}
	var notesPtr *string
	if notes.Valid {
		v := notes.String
		notesPtr = &v
	}

	var currentEmp *employeeCompact
	if lastEmpFullName.Valid && lastEmployeeIDText.Valid {
		parsedID, parseErr := uuid.Parse(lastEmployeeIDText.String)
		if parseErr == nil {
		emailPtr := (*string)(nil)
		if lastEmpEmail.Valid {
			v := lastEmpEmail.String
			emailPtr = &v
		}
		deptPtr := (*string)(nil)
		if lastEmpDepartment.Valid {
			v := lastEmpDepartment.String
			deptPtr = &v
		}
		currentEmp = &employeeCompact{
			ID:         parsedID,
			FullName:   lastEmpFullName.String,
			Email:      emailPtr,
			Department: deptPtr,
		}
		}
	}

	rows, err := pool.Query(req.Context(), `
		SELECT
			ae.id,
			ae.event_type,
			ae.occurred_at,
			ae.performed_by,
			ae.comment,
			emp.id::text,
			emp.full_name,
			emp.email,
			emp.department
		FROM assignment_events ae
		LEFT JOIN employees emp ON emp.id = ae.employee_id
		WHERE ae.equipment_id = $1
		ORDER BY ae.occurred_at DESC, ae.id DESC
		LIMIT $2
	`, id, lastEventsLimit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	defer rows.Close()

	events := make([]equipmentEventItem, 0)
	for rows.Next() {
		var ev equipmentEventItem
		var comment sql.NullString
		var empIDText sql.NullString
		var empFullName sql.NullString
		var empEmail sql.NullString
		var empDepartment sql.NullString
		var occurredAt time.Time

		if err := rows.Scan(&ev.ID, &ev.EventType, &occurredAt, &ev.PerformedBy, &comment, &empIDText, &empFullName, &empEmail, &empDepartment); err != nil {
			writeError(w, http.StatusInternalServerError, "db_error", err.Error())
			return
		}

		ev.OccurredAt = occurredAt.Format(timeRFC3339())
		if comment.Valid {
			v := comment.String
			ev.Comment = &v
		}

		if empIDText.Valid && empFullName.Valid {
			parsedID, parseErr := uuid.Parse(empIDText.String)
			if parseErr == nil {
			emailPtr := (*string)(nil)
			if empEmail.Valid {
				v := empEmail.String
				emailPtr = &v
			}
			deptPtr := (*string)(nil)
			if empDepartment.Valid {
				v := empDepartment.String
				deptPtr = &v
			}
			ev.Employee = &employeeCompact{
				ID:         parsedID,
				FullName:   empFullName.String,
				Email:      emailPtr,
				Department: deptPtr,
			}
			}
		}

		events = append(events, ev)
	}
	if rows.Err() != nil {
		writeError(w, http.StatusInternalServerError, "db_error", rows.Err().Error())
		return
	}

	_ = jsonWrite(w, http.StatusOK, map[string]any{
		"equipment": map[string]any{
			"id":                eqID,
			"inventory_number": invNum,
			"name":              name,
			"category":         catPtr,
			"status":            status,
			"serial_number":    serialPtr,
			"notes":             notesPtr,
			"created_at":        createdAt.Format(timeRFC3339()),
			"updated_at":        updatedAt.Format(timeRFC3339()),
			"current_employee": currentEmp,
		},
		"last_events": events,
	})
}

func handleEquipmentPatch(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	idStr := chi.URLParam(req, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return
	}

	var body equipmentPatchRequest
	dec := json.NewDecoder(req.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	if body.Status != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "status must be changed via /events")
		return
	}

	if body.InventoryNumber == nil && body.Name == nil && body.Category == nil && body.SerialNumber == nil && body.Notes == nil {
		writeError(w, http.StatusBadRequest, "validation_error", "no fields to update")
		return
	}

	var categoryVal any = nil
	if body.Category != nil {
		categoryVal = *body.Category
	}
	var serialVal any = nil
	if body.SerialNumber != nil {
		serialVal = *body.SerialNumber
	}
	var notesVal any = nil
	if body.Notes != nil {
		notesVal = *body.Notes
	}

	var updatedAt time.Time
	var updatedCreatedAt time.Time
	var invNum string
	var name string
	var status string
	var createdCategory sql.NullString
	var createdSerial sql.NullString
	var createdNotes sql.NullString

	err = pool.QueryRow(req.Context(), `
		UPDATE equipment
		SET inventory_number = COALESCE($1, inventory_number),
		    name = COALESCE($2, name),
		    category = COALESCE($3, category),
		    serial_number = COALESCE($4, serial_number),
		    notes = COALESCE($5, notes)
		WHERE id=$6
		RETURNING inventory_number, name, status, category, serial_number, notes, created_at, updated_at
	`, nullableString(body.InventoryNumber), nullableString(body.Name), categoryVal, serialVal, notesVal, id).Scan(
		&invNum, &name, &status, &createdCategory, &createdSerial, &createdNotes, &updatedCreatedAt, &updatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not_found", "equipment not found")
			return
		}
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "conflict", "inventory_number already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	var catPtr *string
	if createdCategory.Valid {
		v := createdCategory.String
		catPtr = &v
	}
	var serialPtr *string
	if createdSerial.Valid {
		v := createdSerial.String
		serialPtr = &v
	}
	var notesPtr *string
	if createdNotes.Valid {
		v := createdNotes.String
		notesPtr = &v
	}

	_ = jsonWrite(w, http.StatusOK, map[string]any{
		"id":                id,
		"inventory_number": invNum,
		"name":              name,
		"category":         catPtr,
		"status":            status,
		"serial_number":    serialPtr,
		"notes":             notesPtr,
		"created_at":        updatedCreatedAt.Format(timeRFC3339()),
		"updated_at":        updatedAt.Format(timeRFC3339()),
	})
}

func handleEquipmentCreateEvent(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	idStr := chi.URLParam(req, "id")
	eqID, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid equipment id")
		return
	}

	var body equipmentEventCreateRequest
	dec := json.NewDecoder(req.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if body.EventType == "" || body.PerformedBy == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "event_type and performed_by are required")
		return
	}
	if !isValidEventType(body.EventType) {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid event_type")
		return
	}

	switch body.EventType {
	case "assign":
		if body.EmployeeID == nil {
			writeError(w, http.StatusBadRequest, "validation_error", "employee_id is required for assign")
			return
		}
	case "return":
		if body.EmployeeID != nil {
			writeError(w, http.StatusBadRequest, "validation_error", "employee_id must be empty for return")
			return
		}
	case "write_off":
		if body.EmployeeID != nil {
			writeError(w, http.StatusBadRequest, "validation_error", "employee_id must be empty for write_off")
			return
		}
	}

	occurredAt := time.Now()
	if body.OccurredAt != nil {
		occurredAt = *body.OccurredAt
	}

	tx, err := pool.Begin(req.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	defer func() { _ = tx.Rollback(req.Context()) }()

	var currentStatus string
	err = tx.QueryRow(req.Context(), `SELECT status FROM equipment WHERE id=$1 FOR UPDATE`, eqID).Scan(&currentStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not_found", "equipment not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	newStatus := currentStatus
	var employeeID any = nil

	switch body.EventType {
	case "assign":
		if currentStatus == "written_off" {
			writeError(w, http.StatusConflict, "conflict", "cannot assign written_off equipment")
			return
		}

		// validate employee exists
		var exists bool
		if err := tx.QueryRow(req.Context(), `SELECT EXISTS (SELECT 1 FROM employees WHERE id=$1)`, *body.EmployeeID).Scan(&exists); err != nil {
			writeError(w, http.StatusInternalServerError, "db_error", err.Error())
			return
		}
		if !exists {
			writeError(w, http.StatusNotFound, "not_found", "employee not found")
			return
		}

		newStatus = "assigned"
		employeeID = *body.EmployeeID
	case "return":
		if currentStatus != "assigned" {
			writeError(w, http.StatusConflict, "conflict", "return is allowed only for assigned equipment")
			return
		}
		newStatus = "in_stock"
	case "write_off":
		newStatus = "written_off"
	}

	if _, err := tx.Exec(req.Context(), `UPDATE equipment SET status=$1 WHERE id=$2`, newStatus, eqID); err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	var commentVal any = nil
	if body.Comment != nil {
		commentVal = *body.Comment
	}

	var createdEventID uuid.UUID
	err = tx.QueryRow(req.Context(), `
		INSERT INTO assignment_events(equipment_id, employee_id, event_type, occurred_at, performed_by, comment)
		VALUES($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, eqID, employeeID, body.EventType, occurredAt, body.PerformedBy, commentVal).Scan(&createdEventID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "db_constraint", err.Error())
		return
	}

	if err := tx.Commit(req.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	var employee *employeeCompact
	if body.EventType == "assign" && body.EmployeeID != nil {
		var fullName string
		var email sql.NullString
		var department sql.NullString
		if err := pool.QueryRow(req.Context(), `
			SELECT full_name, email, department FROM employees WHERE id=$1
		`, *body.EmployeeID).Scan(&fullName, &email, &department); err == nil {
			var emailPtr *string
			if email.Valid {
				v := email.String
				emailPtr = &v
			}
			var depPtr *string
			if department.Valid {
				v := department.String
				depPtr = &v
			}
			employee = &employeeCompact{
				ID:         *body.EmployeeID,
				FullName:   fullName,
				Email:      emailPtr,
				Department: depPtr,
			}
		}
	}

	var commentPtr *string
	if body.Comment != nil {
		v := *body.Comment
		commentPtr = &v
	}

	_ = jsonWrite(w, http.StatusCreated, map[string]any{
		"id":          createdEventID,
		"event_type":  body.EventType,
		"occurred_at": occurredAt.Format(timeRFC3339()),
		"performed_by": body.PerformedBy,
		"comment":     commentPtr,
		"employee":    employee,
	})
}

func handleEquipmentListEvents(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	idStr := chi.URLParam(req, "id")
	eqID, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid equipment id")
		return
	}

	limit := queryInt(req, "limit", 20, 1, 100)
	cursor := queryInt(req, "cursor", 0, 0, 1000000) // MVP: cursor == offset
	offset := cursor

	rows, err := pool.Query(req.Context(), `
		SELECT
			ae.id,
			ae.event_type,
			ae.occurred_at,
			ae.performed_by,
			ae.comment,
			emp.id::text,
			emp.full_name,
			emp.email,
			emp.department
		FROM assignment_events ae
		LEFT JOIN employees emp ON emp.id = ae.employee_id
		WHERE ae.equipment_id = $1
		ORDER BY ae.occurred_at DESC, ae.id DESC
		LIMIT $2 OFFSET $3
	`, eqID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	defer rows.Close()

	items := make([]equipmentEventItem, 0)
	for rows.Next() {
		var ev equipmentEventItem
		var comment sql.NullString
		var empIDText sql.NullString
		var empFullName sql.NullString
		var empEmail sql.NullString
		var empDepartment sql.NullString
		var occurredAt time.Time

		if err := rows.Scan(&ev.ID, &ev.EventType, &occurredAt, &ev.PerformedBy, &comment, &empIDText, &empFullName, &empEmail, &empDepartment); err != nil {
			writeError(w, http.StatusInternalServerError, "db_error", err.Error())
			return
		}
		ev.OccurredAt = occurredAt.Format(timeRFC3339())
		if comment.Valid {
			v := comment.String
			ev.Comment = &v
		}

		if empIDText.Valid && empFullName.Valid {
			parsedID, parseErr := uuid.Parse(empIDText.String)
			if parseErr == nil {
			emailPtr := (*string)(nil)
			if empEmail.Valid {
				v := empEmail.String
				emailPtr = &v
			}
			deptPtr := (*string)(nil)
			if empDepartment.Valid {
				v := empDepartment.String
				deptPtr = &v
			}
			ev.Employee = &employeeCompact{
				ID:         parsedID,
				FullName:   empFullName.String,
				Email:      emailPtr,
				Department: deptPtr,
			}
			}
		}
		items = append(items, ev)
	}
	if rows.Err() != nil {
		writeError(w, http.StatusInternalServerError, "db_error", rows.Err().Error())
		return
	}

	var nextCursor *int
	if len(items) == limit {
		n := offset + limit
		nextCursor = &n
	}

	_ = jsonWrite(w, http.StatusOK, map[string]any{
		"items": items,
		"next_cursor": nextCursor,
	})
}

func isValidEquipmentStatus(s string) bool {
	return s == "in_stock" || s == "assigned" || s == "written_off"
}

func isValidEventType(t string) bool {
	return t == "assign" || t == "return" || t == "write_off"
}

func nullableString(v *string) any {
	if v == nil {
		return nil
	}
	return *v
}

// isUniqueViolation is defined in employees_routes.go; we re-use it here.

