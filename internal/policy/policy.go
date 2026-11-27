package policy

type Role string

const (
	Owner      Role = "owner"
	Accountant Role = "accountant"
	Sales      Role = "sales"
	Purchasing Role = "purchasing"
	Stock      Role = "stock"
	Viewer     Role = "viewer"
)

var Roles = []Role{Owner, Accountant, Sales, Purchasing, Stock, Viewer}

func ValidRole(r string) bool {
	for _, x := range Roles {
		if string(x) == r {
			return true
		}
	}
	return false
}

type Action string

const (
	UsersManage    Action = "users.manage"
	SettingsManage Action = "settings.manage"
	AuditRead      Action = "audit.read"
	LedgerPost     Action = "ledger.post"
	LedgerDraft    Action = "ledger.draft"
	SalesDraft     Action = "sales.draft"
	SalesPost      Action = "sales.post"
	PurchaseDraft  Action = "purchase.draft"
	PurchasePost   Action = "purchase.post"
	StockDraft     Action = "stock.draft"
	StockPost      Action = "stock.post"
	ReportsRead    Action = "reports.read"
)

var AllActions = []Action{UsersManage, SettingsManage, AuditRead, LedgerPost, LedgerDraft, SalesDraft, SalesPost,
	PurchaseDraft, PurchasePost, StockDraft, StockPost, ReportsRead}

var reads = map[Action]bool{AuditRead: true, ReportsRead: true}

var grants = map[Role][]Action{
	Owner: {UsersManage, SettingsManage, AuditRead, LedgerPost, LedgerDraft, SalesDraft, SalesPost,
		PurchaseDraft, PurchasePost, StockDraft, StockPost, ReportsRead},
	Accountant: {AuditRead, LedgerPost, LedgerDraft, SalesDraft, SalesPost, PurchaseDraft, PurchasePost,
		StockDraft, StockPost, ReportsRead},
	Sales:      {SalesDraft, ReportsRead},
	Purchasing: {PurchaseDraft, ReportsRead},
	Stock:      {StockDraft, ReportsRead},
	Viewer:     {ReportsRead},
}

type Principal struct {
	UserID   string `json:"userId"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     Role   `json:"role"`
	AppToken bool   `json:"appToken"`
	ReadOnly bool   `json:"readOnly"`
}

func Can(p *Principal, a Action) bool {
	if p == nil {
		return false
	}
	if p.ReadOnly && !reads[a] {
		return false
	}
	for _, g := range grants[p.Role] {
		if g == a {
			return true
		}
	}
	return false
}
