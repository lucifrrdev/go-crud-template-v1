package data

type MenuItem struct {
	Title    string
	Link     string
	Icon     string
	Badge    string
	Active   bool
	Children []MenuItem
	IsLabel  bool
	Roles    []string // <-- role yang boleh lihat menu ini
}

// SidebarMenu
var SidebarMenu = []MenuItem{
	{
		Title:   "GENERAL REPORTS",
		IsLabel: true,
		Roles:   []string{"root", "admin", "user"}, // hanya root/admin yang lihat
	},
	{
		Title: "Dashboards",
		Link:  "javascript:;",
		Icon:  "circle-gauge",
		Badge: "4",
		Roles: []string{"root", "admin", "user"}, // semua role boleh lihat
		Children: []MenuItem{
			{Title: "Statistik", Link: "/", Icon: "square-activity", Roles: []string{"root", "admin"}},
			{Title: "Overview 3", Link: "/", Icon: "square-activity", Roles: []string{"root", "user"}},
		},
	},
	{
		Title:   "USER MANAGEMENT",
		IsLabel: true,
		Roles:   []string{"root"},
	},
	{
		Title: "Users",
		Link:  "/users",
		Icon:  "user",
		Roles: []string{"root", "admin"},
	},
	{
		Title:   "TOP-UP GAME",
		IsLabel: true,
		Roles:   []string{"root", "admin"},
	},
	{
		Title: "Top-up Admin",
		Link:  "javascript:;",
		Icon:  "gamepad",
		Roles: []string{"root", "admin"},
		Children: []MenuItem{
			{Title: "List Orders", Link: "/topup/orders", Icon: "list-check", Roles: []string{"root", "admin"}},
			{Title: "Add Balance", Link: "/topup/add", Icon: "plus-circle", Roles: []string{"root", "admin"}},
			{Title: "History", Link: "/topup/history", Icon: "clock", Roles: []string{"root", "admin"}},
		},
	},
}
