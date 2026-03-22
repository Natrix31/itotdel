package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/pgconn"
)

type employeeListItem struct {
	ID         uuid.UUID `json:"id"`
	FullName   string    `json:"full_name"`
	Email      *string   `json:"email"`
	Department *string   `json:"department"`
	CreatedAt  string    `json:"created_at"`
}

type employeeCreateRequest struct {
	FullName   string  `json:"full_name"`
	Email      *string `json:"email"`
	Department *string `json:"department"`
}

type employeePatchRequest struct {
	FullName   *string `json:"full_name,omitempty"`
	Email      *string `json:"email,omitempty"`
	Department *string `json:"department,omitempty"`
}

func registerEmployeesRoutes(r chi.Router, pool *pgxpool.Pool) {
	r.Get("/employees", func(w http.ResponseWriter, req *http.Request) {
		handleEmployeeList(w, req, pool)
	})
	r.Post("/employees", func(w http.ResponseWriter, req *http.Request) {
		handleEmployeeCreate(w, req, pool)
	})
	r.Get("/employees/{id}", func(w http.ResponseWriter, req *http.Request) {
		handleEmployeeGet(w, req, pool)
	})
	r.Patch("/employees/{id}", func(w http.ResponseWriter, req *http.Request) {
		handleEmployeePatch(w, req, pool)
	})
	r.Delete("/employees/{id}", func(w http.ResponseWriter, req *http.Request) {
		handleEmployeeDelete(w, req, pool)
	})
}

func handleEmployeeList(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	q := req.URL.Query().Get("q")

	rows, err := pool.Query(req.Context(), `
		SELECT id, full_name, email, department, created_at
		FROM employees
		WHERE $1 = '' OR full_name ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%' OR department ILIKE '%' || $1 || '%'
		ORDER BY created_at DESC
		LIMIT 200
	`, q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	defer rows.Close()

	items := make([]employeeListItem, 0)
	for rows.Next() {
		var id uuid.UUID
		var fullName string
		var email sql.NullString
		var department sql.NullString
		var createdAtStr string

		// created_at: timestamptz -> string via time scan
		var createdAtTime sql.NullTime
		if err := rows.Scan(&id, &fullName, &email, &department, &createdAtTime); err != nil {
			writeError(w, http.StatusInternalServerError, "db_error", err.Error())
			return
		}
		if createdAtTime.Valid {
			createdAtStr = createdAtTime.Time.Format(timeRFC3339())
		}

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

		items = append(items, employeeListItem{
			ID:         id,
			FullName:   fullName,
			Email:      emailPtr,
			Department: depPtr,
			CreatedAt:  createdAtStr,
		})
	}
	if rows.Err() != nil {
		writeError(w, http.StatusInternalServerError, "db_error", rows.Err().Error())
		return
	}

	_ = jsonWrite(w, http.StatusOK, map[string]any{"items": items})
}

func handleEmployeeCreate(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	var body employeeCreateRequest
	if err := readJSONBody(req, &body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if body.FullName == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "full_name is required")
		return
	}

	var email *sql.NullString
	var department *sql.NullString
	if body.Email != nil {
		tmp := sql.NullString{String: *body.Email, Valid: true}
		email = &tmp
	}
	if body.Department != nil {
		tmp := sql.NullString{String: *body.Department, Valid: true}
		department = &tmp
	}

	var createdID uuid.UUID
	var createdAtTime sql.NullTime
	var createdEmail sql.NullString
	var createdDept sql.NullString

	err := pool.QueryRow(req.Context(), `
		INSERT INTO employees(full_name, email, department)
		VALUES($1, $2, $3)
		RETURNING id, full_name, email, department, created_at
	`, body.FullName, maybeNullStringPtr(email), maybeNullStringPtr(department)).
		Scan(&createdID, new(string), &createdEmail, &createdDept, &createdAtTime)

	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "conflict", "employee with same email already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	var emailPtr *string
	if createdEmail.Valid {
		v := createdEmail.String
		emailPtr = &v
	}
	var depPtr *string
	if createdDept.Valid {
		v := createdDept.String
		depPtr = &v
	}

	createdAtStr := ""
	if createdAtTime.Valid {
		createdAtStr = createdAtTime.Time.Format(timeRFC3339())
	}

	_ = jsonWrite(w, http.StatusCreated, map[string]any{
		"id":          createdID,
		"full_name":   body.FullName,
		"email":       emailPtr,
		"department":  depPtr,
		"created_at":  createdAtStr,
	})
}

func handleEmployeeGet(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	idStr := chi.URLParam(req, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return
	}

	var fullName string
	var email sql.NullString
	var department sql.NullString
	var createdAtTime sql.NullTime

	err = pool.QueryRow(req.Context(), `
		SELECT full_name, email, department, created_at
		FROM employees WHERE id=$1
	`, id).Scan(&fullName, &email, &department, &createdAtTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not_found", "employee not found")
			return
		}
		// pgx does not use pgxpool.ErrNoRows; handle via pgx ErrNoRows using errors.Is with pgx.ErrNoRows.
		if errors.Is(err, context.Canceled) {
			writeError(w, http.StatusRequestTimeout, "timeout", "request cancelled")
			return
		}
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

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

	createdAtStr := ""
	if createdAtTime.Valid {
		createdAtStr = createdAtTime.Time.Format(timeRFC3339())
	}

	_ = jsonWrite(w, http.StatusOK, map[string]any{
		"id":          id,
		"full_name":   fullName,
		"email":       emailPtr,
		"department":  depPtr,
		"created_at":  createdAtStr,
	})
}

func handleEmployeePatch(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	idStr := chi.URLParam(req, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return
	}

	var body employeePatchRequest
	if err := readJSONBody(req, &body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	if body.FullName == nil && body.Email == nil && body.Department == nil {
		writeError(w, http.StatusBadRequest, "validation_error", "no fields to update")
		return
	}

	// В MVP: если email/department должны быть null, сейчас это не поддерживаем (нет способа отличить null от отсутствия поля в JSON).
	// Поэтому nil => не обновлять.
	var fullNameVal *string = body.FullName
	var emailVal *string = body.Email
	var departmentVal *string = body.Department

	var updatedAtTime sql.NullTime
	var fullName string
	var email sql.NullString
	var department sql.NullString

	err = pool.QueryRow(req.Context(), `
		UPDATE employees
		SET full_name = COALESCE($1, full_name),
		    email = COALESCE($2, email),
		    department = COALESCE($3, department)
		WHERE id=$4
		RETURNING full_name, email, department, created_at
	`, fullNameVal, emailVal, departmentVal, id).Scan(&fullName, &email, &department, &updatedAtTime)
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "conflict", "employee with same email already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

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

	_ = jsonWrite(w, http.StatusOK, map[string]any{
		"id":          id,
		"full_name":   fullName,
		"email":       emailPtr,
		"department":  depPtr,
	})
}

func handleEmployeeDelete(w http.ResponseWriter, req *http.Request, pool *pgxpool.Pool) {
	idStr := chi.URLParam(req, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return
	}

	// Запрещаем удаление, если у сотрудника есть хотя бы одна запись 'assign' в истории.
	var hasAssigned bool
	err = pool.QueryRow(req.Context(), `
		SELECT EXISTS (
			SELECT 1
			FROM assignment_events
			WHERE employee_id=$1 AND event_type='assign'
		)
	`, id).Scan(&hasAssigned)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	if hasAssigned {
		writeError(w, http.StatusConflict, "conflict", "employee has active assignment history")
		return
	}

	ct, err := pool.Exec(req.Context(), `DELETE FROM employees WHERE id=$1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	if ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not_found", "employee not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// unique_violation
		return pgErr.Code == "23505"
	}
	return false
}

func maybeNullStringPtr(v *sql.NullString) any {
	if v == nil || !v.Valid {
		return nil
	}
	return v.String
}

func timeRFC3339() string {
	// Упрощённый формат, чтобы не тащить time.RFC3339 в каждый scan.
	return "2006-01-02T15:04:05Z07:00"
}

