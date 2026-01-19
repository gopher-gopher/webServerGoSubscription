package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"
	"webServerGoSubscription/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name         string
		subscription *models.Subscription
		setupMock    func(mock sqlmock.Sqlmock)
		wantErr      bool
		expectedID   int64
	}{
		{
			name: "successful add",
			subscription: &models.Subscription{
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
			wantErr:    false,
			expectedID: 1,
		},
		{
			name: "transaction begin error",
			subscription: &models.Subscription{
				ServiceName: "Netflix",
				Price:       9.99,
				UserID:      uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			wantErr: true,
		},
		{
			name: "insert error",
			subscription: &models.Subscription{
				ServiceName: "Netflix",
				Price:       9.99,
				UserID:      uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(`INSERT INTO subscriptions`).
					WithArgs("Netflix", 9.99, uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"), time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)).
					WillReturnError(sql.ErrNoRows)
				mock.ExpectRollback()
			},
			wantErr: true,
		},
		{
			name: "commit error",
			subscription: &models.Subscription{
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
				mock.ExpectCommit().WillReturnError(sql.ErrTxDone)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			tt.setupMock(mock)

			err = Add(context.Background(), db, tt.subscription)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedID, tt.subscription.ID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetByID(t *testing.T) {
	tests := []struct {
		name      string
		id        int64
		setupMock func(mock sqlmock.Sqlmock)
		wantErr   bool
		wantSub   *models.Subscription
	}{
		{
			name: "successful get",
			id:   1,
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "service_name", "price", "user_id", "start_date"}).
					AddRow(1, "Netflix", 9.99, uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"), time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
				mock.ExpectQuery(`SELECT id, service_name, price, user_id, start_date`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			wantErr: false,
			wantSub: &models.Subscription{
				ID:          1,
				ServiceName: "Netflix",
				Price:       9.99,
				UserID:      uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
		{
			name: "not found",
			id:   999,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT id, service_name, price, user_id, start_date`).
					WithArgs(999).
					WillReturnError(sql.ErrNoRows)
			},
			wantErr: false,
			wantSub: nil,
		},
		{
			name: "database error",
			id:   1,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT id, service_name, price, user_id, start_date`).
					WithArgs(1).
					WillReturnError(sql.ErrConnDone)
			},
			wantErr: true,
			wantSub: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			tt.setupMock(mock)

			sub, err := GetByID(context.Background(), db, tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.wantSub == nil {
					assert.Nil(t, sub)
				} else {
					assert.Equal(t, tt.wantSub.ID, sub.ID)
					assert.Equal(t, tt.wantSub.ServiceName, sub.ServiceName)
					assert.Equal(t, tt.wantSub.Price, sub.Price)
					assert.Equal(t, tt.wantSub.UserID, sub.UserID)
					assert.Equal(t, tt.wantSub.StartDate, sub.StartDate)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name         string
		subscription *models.Subscription
		setupMock    func(mock sqlmock.Sqlmock)
		wantErr      bool
	}{
		{
			name: "successful update",
			subscription: &models.Subscription{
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
			wantErr: false,
		},
		{
			name: "transaction begin error",
			subscription: &models.Subscription{
				ID:          1,
				ServiceName: "Netflix Premium",
				Price:       15.99,
				UserID:      uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			wantErr: true,
		},
		{
			name: "update error",
			subscription: &models.Subscription{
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
					WillReturnError(sql.ErrConnDone)
				mock.ExpectRollback()
			},
			wantErr: true,
		},
		{
			name: "not found",
			subscription: &models.Subscription{
				ID:          999,
				ServiceName: "Netflix Premium",
				Price:       15.99,
				UserID:      uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(`UPDATE subscriptions`).
					WithArgs("Netflix Premium", 15.99, uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"), time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), 999).
					WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectRollback()
			},
			wantErr: true,
		},
		{
			name: "commit error",
			subscription: &models.Subscription{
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
				mock.ExpectCommit().WillReturnError(sql.ErrTxDone)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			tt.setupMock(mock)

			err = Update(context.Background(), db, tt.subscription)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name      string
		id        int64
		setupMock func(mock sqlmock.Sqlmock)
		wantErr   bool
	}{
		{
			name: "successful delete",
			id:   1,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(`DELETE FROM subscriptions`).
					WithArgs(1).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "transaction begin error",
			id:   1,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			wantErr: true,
		},
		{
			name: "delete error",
			id:   1,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(`DELETE FROM subscriptions`).
					WithArgs(1).
					WillReturnError(sql.ErrConnDone)
				mock.ExpectRollback()
			},
			wantErr: true,
		},
		{
			name: "not found",
			id:   999,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(`DELETE FROM subscriptions`).
					WithArgs(999).
					WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectRollback()
			},
			wantErr: true,
		},
		{
			name: "commit error",
			id:   1,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(`DELETE FROM subscriptions`).
					WithArgs(1).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit().WillReturnError(sql.ErrTxDone)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			tt.setupMock(mock)

			err = Delete(context.Background(), db, tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetSumByUserID(t *testing.T) {
	userID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	tests := []struct {
		name        string
		userID      uuid.UUID
		serviceName string
		startDate   string
		setupMock   func(mock sqlmock.Sqlmock)
		wantErr     bool
		wantTotal   float64
	}{
		{
			name:        "successful sum without filters",
			userID:      userID,
			serviceName: "",
			startDate:   "",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"COALESCE(SUM(price), 0)"}).AddRow(29.97)
				mock.ExpectQuery(`SELECT COALESCE\(SUM\(price\), 0\) FROM subscriptions WHERE user_id`).
					WithArgs(userID).
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantTotal: 29.97,
		},
		{
			name:        "successful sum with service name filter",
			userID:      userID,
			serviceName: "Netflix",
			startDate:   "",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"COALESCE(SUM(price), 0)"}).AddRow(9.99)
				mock.ExpectQuery(`SELECT COALESCE\(SUM\(price\), 0\) FROM subscriptions WHERE user_id`).
					WithArgs(userID, "%Netflix%").
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantTotal: 9.99,
		},
		{
			name:        "successful sum with start date filter",
			userID:      userID,
			serviceName: "",
			startDate:   "2024-01-01",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"COALESCE(SUM(price), 0)"}).AddRow(19.98)
				mock.ExpectQuery(`SELECT COALESCE\(SUM\(price\), 0\) FROM subscriptions WHERE user_id`).
					WithArgs(userID, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)).
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantTotal: 19.98,
		},
		{
			name:        "successful sum with both filters",
			userID:      userID,
			serviceName: "Netflix",
			startDate:   "2024-01-01",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"COALESCE(SUM(price), 0)"}).AddRow(9.99)
				mock.ExpectQuery(`SELECT COALESCE\(SUM\(price\), 0\) FROM subscriptions WHERE user_id`).
					WithArgs(userID, "%Netflix%", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)).
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantTotal: 9.99,
		},
		{
			name:        "invalid date format",
			userID:      userID,
			serviceName: "",
			startDate:   "invalid-date",
			setupMock:   func(mock sqlmock.Sqlmock) {},
			wantErr:     true,
			wantTotal:   0,
		},
		{
			name:        "database error",
			userID:      userID,
			serviceName: "",
			startDate:   "",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT COALESCE\(SUM\(price\), 0\) FROM subscriptions WHERE user_id`).
					WithArgs(userID).
					WillReturnError(sql.ErrConnDone)
			},
			wantErr:   true,
			wantTotal: 0,
		},
		{
			name:        "empty result",
			userID:      userID,
			serviceName: "",
			startDate:   "",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"COALESCE(SUM(price), 0)"}).AddRow(0)
				mock.ExpectQuery(`SELECT COALESCE\(SUM\(price\), 0\) FROM subscriptions WHERE user_id`).
					WithArgs(userID).
					WillReturnRows(rows)
			},
			wantErr:   false,
			wantTotal: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			tt.setupMock(mock)

			total, err := GetSumByUserID(context.Background(), db, tt.userID, tt.serviceName, tt.startDate)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantTotal, total)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
