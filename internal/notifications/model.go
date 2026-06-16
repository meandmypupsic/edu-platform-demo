package notifications

type StudentStatus string

const (
	StatusActive        StudentStatus = "active"
	StatusAcademicLeave StudentStatus = "academic_leave"
	StatusExpelled      StudentStatus = "expelled"
)

type Student struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	Group  string        `json:"group"`
	Status StudentStatus `json:"status"`
}

type Lesson struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Group    string `json:"group"`
	StartsAt string `json:"starts_at"`
}
