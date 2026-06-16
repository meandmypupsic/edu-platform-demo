package main

import (
	"flag"
	"fmt"
	"os"

	"edu-platform-demo/internal/notifications"
)

func main() {
	lessonID := flag.String("lesson-id", "lesson-001", "lesson id")
	studentsPath := flag.String("students", "data/students.json", "path to students json")
	lessonsPath := flag.String("lessons", "data/lessons.json", "path to lessons json")
	flag.Parse()

	students, err := notifications.LoadStudents(*studentsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lesson-notifier: load students: %v\n", err)
		os.Exit(2)
	}

	lessons, err := notifications.LoadLessons(*lessonsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lesson-notifier: load lessons: %v\n", err)
		os.Exit(2)
	}

	lesson, err := notifications.FindLesson(lessons, *lessonID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lesson-notifier: %v\n", err)
		os.Exit(2)
	}

	recipients := notifications.RecipientsForLesson(lesson, students)

	fmt.Printf("Recipients for lesson %s:\n", lesson.ID)
	for _, recipient := range recipients {
		fmt.Printf("- %s %s %s\n", recipient.ID, recipient.Name, recipient.Status)
	}
}
