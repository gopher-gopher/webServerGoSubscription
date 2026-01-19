package http_server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"webServerGoSubscription/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

func setupTestServer(db *sql.DB) *HttpServer {
	bunDB := bun.NewDB(db, pgdialect.New())
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Suppress logs during testing

	return &HttpServer{
		Sql:    bunDB,
		Logger: logger,
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		setupMock      func(mock sqlmock.Sqlmock)
		expectedStatus int
		expectedError  bool
	}{
		{
			name: "successful add",
			requestBody: models.Subscription{
				ServiceName: "Netflix",
				Price:       9.99,
				UserID:      uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(`INSERT INTO subscriptions`).
					WithArgs("Netflix", 9.99, uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"), time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:           "invalid JSON",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name: "database error",
			requestBody: models.Subscription{
				ServiceName: "Netflix",
				Price:       9.99,
				UserID:      uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			if tt.setupMock != nil {
				tt.setupMock(mock)
			}

			server := setupTestServer(db)

			var bodyBytes []byte
			if str, ok := tt.requestBody.(string); ok {
				bodyBytes = []byte(str)
			} else {
				bodyBytes, err = json.Marshal(tt.requestBody)
				require.NoError(t, err)
			}

			req := httptest.NewRequest("POST", "/add/", bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.Add(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var resp Response
			err = json.Unmarshal(w.Body.Bytes(), &resp)
			require.NoError(t, err)
			assert.Equal(t, tt.expectedError, resp.Errors)

			if tt.setupMock != nil {
				assert.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		name           string
		queryID        string
		setupMock      func(mock sqlmock.Sqlmock)
		expectedStatus int
		expectedError  bool
	}{
		{
			name:    "successful get",
			queryID: "1",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "service_name", "price", "user_id", "start_date"}).
					AddRow(1, "Netflix", 9.99, uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"), time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
				mock.ExpectQuery(`SELECT id, service_name, price, user_id, start_date`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:           "invalid id",
			queryID:        "invalid",
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:    "not found",
			queryID: "999",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT id, service_name, price, user_id, start_date`).
					WithArgs(999).
					WillReturnError(sql.ErrNoRows)
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:    "database error",
			queryID: "1",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT id, service_name, price, user_id, start_date`).
					WithArgs(1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			if tt.setupMock != nil {
				tt.setupMock(mock)
			}

			server := setupTestServer(db)

			req := httptest.NewRequest("GET", "/get/?id="+tt.queryID, nil)
			w := httptest.NewRecorder()

			server.Get(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var sub models.Subscription
				err = json.Unmarshal(w.Body.Bytes(), &sub)
				require.NoError(t, err)
				assert.Equal(t, int64(1), sub.ID)
			} else {
				var resp Response
				err = json.Unmarshal(w.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, tt.expectedError, resp.Errors)
			}

			if tt.setupMock != nil {
				assert.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		setupMock      func(mock sqlmock.Sqlmock)
		expectedStatus int
		expectedError  bool
	}{
		{
			name: "successful update",
			requestBody: models.Subscription{
				ID:          1,
				ServiceName: "Netflix Premium",
				Price:       15.99,
				UserID:      uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(`UPDATE subscriptions`).
					WithArgs("Netflix Premium", 15.99, uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"), time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), 1).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:           "invalid JSON",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name: "database error",
			requestBody: models.Subscription{
				ID:          1,
				ServiceName: "Netflix Premium",
				Price:       15.99,
				UserID:      uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			if tt.setupMock != nil {
				tt.setupMock(mock)
			}

			server := setupTestServer(db)

			var bodyBytes []byte
			if str, ok := tt.requestBody.(string); ok {
				bodyBytes = []byte(str)
			} else {
				bodyBytes, err = json.Marshal(tt.requestBody)
				require.NoError(t, err)
			}

			req := httptest.NewRequest("PATCH", "/update/", bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.Update(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var resp Response
			err = json.Unmarshal(w.Body.Bytes(), &resp)
			require.NoError(t, err)
			assert.Equal(t, tt.expectedError, resp.Errors)

			if tt.setupMock != nil {
				assert.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name           string
		queryID        string
		setupMock      func(mock sqlmock.Sqlmock)
		expectedStatus int
	}{
		{
			name:    "successful delete",
			queryID: "1",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(`DELETE FROM subscriptions`).
					WithArgs(1).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "invalid id",
			queryID:        "invalid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:    "not found",
			queryID: "999",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(`DELETE FROM subscriptions`).
					WithArgs(999).
					WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectRollback()
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:    "database error",
			queryID: "1",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			if tt.setupMock != nil {
				tt.setupMock(mock)
			}

			server := setupTestServer(db)

			req := httptest.NewRequest("DELETE", "/delete/?id="+tt.queryID, nil)
			w := httptest.NewRecorder()

			server.Delete(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.setupMock != nil {
				assert.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}

func TestSumByPeriod(t *testing.T) {
	userID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	tests := []struct {
		name           string
		userID         string
		serviceName    string
		startDate      string
		setupMock      func(mock sqlmock.Sqlmock)
		expectedStatus int
		expectedTotal  float64
		expectedError  bool
	}{
		{
			name:        "successful sum without filters",
			userID:      userID.String(),
			serviceName: "",
			startDate:   "",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"COALESCE(SUM(price), 0)"}).AddRow(29.97)
				mock.ExpectQuery(`SELECT COALESCE\(SUM\(price\), 0\) FROM subscriptions WHERE user_id`).
					WithArgs(userID).
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedTotal:  29.97,
			expectedError:  false,
		},
		{
			name:        "successful sum with filters",
			userID:      userID.String(),
			serviceName: "Netflix",
			startDate:   "2024-01-01",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"COALESCE(SUM(price), 0)"}).AddRow(9.99)
				mock.ExpectQuery(`SELECT COALESCE\(SUM\(price\), 0\) FROM subscriptions WHERE user_id`).
					WithArgs(userID, "%Netflix%", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)).
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedTotal:  9.99,
			expectedError:  false,
		},
		{
			name:           "invalid user_id",
			userID:         "invalid-uuid",
			serviceName:    "",
			startDate:      "",
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:        "invalid date format",
			userID:      userID.String(),
			serviceName: "",
			startDate:   "invalid-date",
			setupMock: func(mock sqlmock.Sqlmock) {
				// No mock needed as date parsing fails before DB query
			},
			expectedStatus: http.StatusInternalServerError,
			expectedError:  false,
		},
		{
			name:        "database error",
			userID:      userID.String(),
			serviceName: "",
			startDate:   "",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT COALESCE\(SUM\(price\), 0\) FROM subscriptions WHERE user_id`).
					WithArgs(userID).
					WillReturnError(sql.ErrConnDone)
			},
			expectedStatus: http.StatusInternalServerError,
			expectedError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			if tt.setupMock != nil {
				tt.setupMock(mock)
			}

			server := setupTestServer(db)

			url := "/sum/?user_id=" + tt.userID
			if tt.serviceName != "" {
				url += "&service_name=" + tt.serviceName
			}
			if tt.startDate != "" {
				url += "&start_date=" + tt.startDate
			}

			req := httptest.NewRequest("GET", url, nil)
			w := httptest.NewRecorder()

			server.SumByPeriod(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var resp SumResponse
				err = json.Unmarshal(w.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, tt.expectedTotal, resp.TotalPrice)
			}

			if tt.setupMock != nil {
				assert.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}

func TestHealth(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	server := setupTestServer(db)

	req := httptest.NewRequest("GET", "/health/", nil)
	w := httptest.NewRecorder()

	server.Health(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "ok", w.Body.String())
}
