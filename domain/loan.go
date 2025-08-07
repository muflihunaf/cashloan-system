package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type LoanStatus string
type LoanType string

const (
	LoanStatusPending   LoanStatus = "pending"
	LoanStatusApproved  LoanStatus = "approved"
	LoanStatusRejected  LoanStatus = "rejected"
	LoanStatusActive    LoanStatus = "active"
	LoanStatusCompleted LoanStatus = "completed"
	LoanStatusDefaulted LoanStatus = "defaulted"

	LoanTypePersonal  LoanType = "personal"
	LoanTypeBusiness  LoanType = "business"
	LoanTypeEmergency LoanType = "emergency"
)

type Loan struct {
	ID                uint            `gorm:"primaryKey" json:"id"`
	UUID              uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();uniqueIndex" json:"uuid"`
	UserID            uint            `json:"user_id" gorm:"not null"`
	LoanApplicationID uint            `json:"loan_application_id" gorm:"not null"`
	Amount            decimal.Decimal `json:"amount" gorm:"type:decimal(15,2);not null"`
	InterestRate      decimal.Decimal `json:"interest_rate" gorm:"type:decimal(5,2);not null"`
	TermMonths        int             `json:"term_months" gorm:"not null"`
	MonthlyPayment    decimal.Decimal `json:"monthly_payment" gorm:"type:decimal(15,2);not null"`
	TotalAmount       decimal.Decimal `json:"total_amount" gorm:"type:decimal(15,2);not null"`
	Status            LoanStatus      `json:"status" gorm:"size:20;default:'pending'"`
	Type              LoanType        `json:"type" gorm:"size:20;not null"`
	DisbursedAt       *time.Time      `json:"disbursed_at"`
	DueDate           time.Time       `json:"due_date"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
	DeletedAt         gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relationships
	User               User                `json:"user,omitempty" gorm:"foreignKey:UserID"`
	LoanApplication    LoanApplication     `json:"loan_application,omitempty" gorm:"foreignKey:LoanApplicationID"`
	RepaymentSchedules []RepaymentSchedule `json:"repayment_schedules,omitempty" gorm:"foreignKey:LoanID"`
	Payments           []Payment           `json:"payments,omitempty" gorm:"foreignKey:LoanID"`
	Penalties          []Penalty           `json:"penalties,omitempty" gorm:"foreignKey:LoanID"`
}

func (l *Loan) BeforeCreate(tx *gorm.DB) error {
	if l.UUID == uuid.Nil {
		l.UUID = uuid.New()
	}
	return nil
}

type LoanRepository interface {
	Create(loan *Loan) error
	GetByID(id uint) (*Loan, error)
	GetByUUID(uuid uuid.UUID) (*Loan, error)
	GetByUserID(userID uint) ([]Loan, error)
	Update(loan *Loan) error
	Delete(id uint) error
	List(limit, offset int) ([]Loan, error)
	GetByStatus(status LoanStatus) ([]Loan, error)
	GetOverdueLoans() ([]Loan, error)
}

type LoanApplication struct {
	ID           uint            `gorm:"primaryKey" json:"id"`
	UUID         uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();uniqueIndex" json:"uuid"`
	UserID       uint            `json:"user_id" gorm:"not null"`
	Amount       decimal.Decimal `json:"amount" gorm:"type:decimal(15,2);not null"`
	Purpose      string          `json:"purpose" gorm:"size:500;not null"`
	Type         LoanType        `json:"type" gorm:"size:20;not null"`
	TermMonths   int             `json:"term_months" gorm:"not null"`
	Status       LoanStatus      `json:"status" gorm:"size:20;default:'pending'"`
	ApprovedBy   *uint           `json:"approved_by"`
	ApprovedAt   *time.Time      `json:"approved_at"`
	RejectedAt   *time.Time      `json:"rejected_at"`
	RejectReason *string         `json:"reject_reason" gorm:"size:1000"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	DeletedAt    gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relationships
	User  User   `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Loans []Loan `json:"loans,omitempty" gorm:"foreignKey:LoanApplicationID"`
}

func (la *LoanApplication) BeforeCreate(tx *gorm.DB) error {
	if la.UUID == uuid.Nil {
		la.UUID = uuid.New()
	}
	return nil
}

type LoanApplicationRepository interface {
	Create(application *LoanApplication) error
	GetByID(id uint) (*LoanApplication, error)
	GetByUUID(uuid uuid.UUID) (*LoanApplication, error)
	GetByUserID(userID uint) ([]LoanApplication, error)
	Update(application *LoanApplication) error
	Delete(id uint) error
	List(limit, offset int) ([]LoanApplication, error)
	GetByStatus(status LoanStatus) ([]LoanApplication, error)
	GetPendingApplications() ([]LoanApplication, error)
}
