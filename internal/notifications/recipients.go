package notifications

func RecipientsForLesson(lesson Lesson, students []Student) []Student {
	var recipients []Student
	for _, student := range students {
		if student.Group != lesson.Group {
			continue
		}

		recipients = append(recipients, student)
	}
	return recipients
}
