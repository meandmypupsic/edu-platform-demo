# Demo Task

## Summary

Lesson notifications are sent to inactive records from student enrollment data

## Description

Users reported that lesson notifications are sent to inactive records from the student enrollment data.

Expected behavior:

- records with status `active` receive lesson notifications;
- records with status `academic_leave` do not receive lesson notifications;
- records with status `expelled` do not receive lesson notifications.

Observed behavior:

- `lesson-notifier` sends notifications to every record in the lesson group.

Please investigate the issue, fix recipient filtering, update tests, and prepare a short PR summary.

## Acceptance Criteria

- `lesson-notifier` returns only active records from student enrollment data for a lesson.
- Records with statuses `academic_leave` and `expelled` are excluded.
- `go test ./...` passes.
- PR summary explains the root cause and verification result.
