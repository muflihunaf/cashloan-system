package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type PaymentStatus string
type PaymentType string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"

	PaymentTypeInstallment PaymentType = "installment"
	PaymentTypePenalty     PaymentType = "penalty"
	PaymentTypeEarly       PaymentType = "early"
)

type Payment struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	UUID          uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();uniqueIndex" json:"uuid"`
	UserID        uint            `json:"user_id" gorm:"not null"`
	LoanID        uint            `json:"loan_id" gorm:"not null"`
	Amount        decimal.Decimal `json:"amount" gorm:"type:decimal(15,2);not null"`
	Type          PaymentType     `json:"type" gorm:"size:20;not null"`
	Status        PaymentStatus   `json:"status" gorm:"size:20;default:'pending'"`
	TransactionID string          `json:"transaction_id" gorm:"size:100;uniqueIndex"`
	PaymentMethod string          `json:"payment_method" gorm:"size:50"`
	PaidAt        *time.Time      `json:"paid_at"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	DeletedAt     gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relationships
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Loan Loan `json:"loan,omitempty" gorm:"foreignKey:LoanID"`
}

func (p *Payment) BeforeCreate(tx *gorm.DB) error {
	if p.UUID == uuid.Nil {
		p.UUID = uuid.New()
	}
	return nil
}

type PaymentRepository interface {
	Create(payment *Payment) error
	GetByID(id uint) (*Payment, error)
	GetByUUID(uuid uuid.UUID) (*Payment, error)
	GetByUserID(userID uint) ([]Payment, error)
	GetByLoanID(loanID uint) ([]Payment, error)
	Update(payment *Payment) error
	Delete(id uint) error
	List(limit, offset int) ([]Payment, error)
	GetByStatus(status PaymentStatus) ([]Payment, error)
	GetByTransactionID(transactionID string) (*Payment, error)
}

type RepaymentSchedule struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	UUID          uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();uniqueIndex" json:"uuid"`
	LoanID        uint            `json:"loan_id" gorm:"not null"`
	InstallmentNo int             `json:"installment_no" gorm:"not null"`
	Amount        decimal.Decimal `json:"amount" gorm:"type:decimal(15,2);not null"`
	Principal     decimal.Decimal `json:"principal" gorm:"type:decimal(15,2);not null"`
	Interest      decimal.Decimal `json:"interest" gorm:"type:decimal(15,2);not null"`
	DueDate       time.Time       `json:"due_date" gorm:"not null"`
	PaidAt        *time.Time      `json:"paid_at"`
	IsPaid        bool            `json:"is_paid" gorm:"default:false"`
	IsOverdue     bool            `json:"is_overdue" gorm:"default:false"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	DeletedAt     gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relationships
	Loan Loan `json:"loan,omitempty" gorm:"foreignKey:LoanID"`
}

func (rs *RepaymentSchedule) BeforeCreate(tx *gorm.DB) error {
	if rs.UUID == uuid.Nil {
		rs.UUID = uuid.New()
	}
	return nil
}

type RepaymentScheduleRepository interface {
	Create(schedule *RepaymentSchedule) error
	GetByID(id uint) (*RepaymentSchedule, error)
	GetByUUID(uuid uuid.UUID) (*RepaymentSchedule, error)
	GetByLoanID(loanID uint) ([]RepaymentSchedule, error)
	Update(schedule *RepaymentSchedule) error
	Delete(id uint) error
	List(limit, offset int) ([]RepaymentSchedule, error)
	GetOverdueSchedules() ([]RepaymentSchedule, error)
	GetUnpaidSchedules(loanID uint) ([]RepaymentSchedule, error)
}

type Penalty struct {
	ID                  uint            `gorm:"primaryKey" json:"id"`
	UUID                uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();uniqueIndex" json:"uuid"`
	LoanID              uint            `json:"loan_id" gorm:"not null"`
	RepaymentScheduleID *uint           `json:"repayment_schedule_id"`
	Amount              decimal.Decimal `json:"amount" gorm:"type:decimal(15,2);not null"`
	Reason              string          `json:"reason" gorm:"size:200;not null"`
	DaysLate            int             `json:"days_late" gorm:"not null"`
	IsPaid              bool            `json:"is_paid" gorm:"default:false"`
	PaidAt              *time.Time      `json:"paid_at"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
	DeletedAt           gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relationships
	Loan              Loan               `json:"loan,omitempty" gorm:"foreignKey:LoanID"`
	RepaymentSchedule *RepaymentSchedule `json:"repayment_schedule,omitempty" gorm:"foreignKey:RepaymentScheduleID"`
}

func (p *Penalty) BeforeCreate(tx *gorm.DB) error {
	if p.UUID == uuid.Nil {
		p.UUID = uuid.New()
	}
	return nil
}

type PenaltyRepository interface {
	Create(penalty *Penalty) error
	GetByID(id uint) (*Penalty, error)
	GetByUUID(uuid uuid.UUID) (*Penalty, error)
	GetByLoanID(loanID uint) ([]Penalty, error)
	Update(penalty *Penalty) error
	Delete(id uint) error
	List(limit, offset int) ([]Penalty, error)
	GetUnpaidPenalties() ([]Penalty, error)
	GetUnpaidPenaltiesByLoan(loanID uint) ([]Penalty, error)
}
