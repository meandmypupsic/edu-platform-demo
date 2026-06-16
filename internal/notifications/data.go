package notifications

import (
	"encoding/json"
	"fmt"
	"os"
)

func LoadStudents(path string) ([]Student, error) {
	var students []Student
	if err := loadJSON(path, &students); err != nil {
		return nil, err
	}
	return students, nil
}

func LoadLessons(path string) ([]Lesson, error) {
	var lessons []Lesson
	if err := loadJSON(path, &lessons); err != nil {
		return nil, err
	}
	return lessons, nil
}

func FindLesson(lessons []Lesson, id string) (Lesson, error) {
	for _, lesson := range lessons {
		if lesson.ID == id {
			return lesson, nil
		}
	}
	return Lesson{}, fmt.Errorf("lesson %q not found", id)
}

func loadJSON(path string, target any) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
