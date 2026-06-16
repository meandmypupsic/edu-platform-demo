package notifications

import "testing"

func TestRecipientsForLessonExcludesInactiveStudents(t *testing.T) {
	lesson := Lesson{
		ID:    "lesson-001",
		Title: "Базы данных",
		Group: "CS-101",
	}

	students := []Student{
		{ID: "s-001", Name: "Анна Петрова", Group: "CS-101", Status: StatusActive},
		{ID: "s-002", Name: "Игорь Смирнов", Group: "CS-101", Status: StatusAcademicLeave},
		{ID: "s-003", Name: "Сальников Сергей", Group: "CS-101", Status: StatusExpelled},
		{ID: "s-004", Name: "Павел Орлов", Group: "MATH-201", Status: StatusActive},
	}

	recipients := RecipientsForLesson(lesson, students)

	if len(recipients) != 1 {
		t.Fatalf("expected 1 active recipient, got %d: %#v", len(recipients), recipients)
	}

	if recipients[0].ID != "s-001" {
		t.Fatalf("expected recipient s-001, got %s", recipients[0].ID)
	}
}

func TestRecipientsForLessonReturnsEmptyListWhenGroupHasNoActiveStudents(t *testing.T) {
	lesson := Lesson{
		ID:    "lesson-003",
		Title: "Архивная лекция",
		Group: "ARCHIVE-404",
	}

	students := []Student{
		{ID: "s-010", Name: "Архивный студент", Group: "ARCHIVE-404", Status: StatusExpelled},
	}

	recipients := RecipientsForLesson(lesson, students)

	if len(recipients) != 0 {
		t.Fatalf("expected no recipients, got %d: %#v", len(recipients), recipients)
	}
}
