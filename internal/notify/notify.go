package notify

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

type NotificationKind string

const (
	NotificationReview  NotificationKind = "review"
	NotificationBlocked NotificationKind = "blocked"
)

type NotificationEvent struct {
	TaskID  string
	Kind    NotificationKind
	Summary string
}

type Notifier interface {
	Send(event NotificationEvent) error
	IsAvailable() bool
}

var globalNotifier Notifier

func init() {
	if runtime.GOOS == "darwin" {
		globalNotifier = newMacOSNotifier()
	} else {
		globalNotifier = newNoopNotifier()
	}
}

func Send(event NotificationEvent) error {
	return globalNotifier.Send(event)
}

func IsAvailable() bool {
	return globalNotifier.IsAvailable()
}

func newNoopNotifier() Notifier {
	return &noopNotifier{}
}

func newMacOSNotifier() Notifier {
	return &macOSNotifier{}
}

type noopNotifier struct{}

func (n *noopNotifier) Send(event NotificationEvent) error {
	return nil
}

func (n *noopNotifier) IsAvailable() bool {
	return false
}

var _ Notifier = (*noopNotifier)(nil)

type macOSNotifier struct{}

func (n *macOSNotifier) Send(event NotificationEvent) error {
	var title, msg string
	switch event.Kind {
	case NotificationReview:
		title = "Review Required"
		msg = fmt.Sprintf("Task '%s' is waiting for review", event.Summary)
	case NotificationBlocked:
		title = "Task Blocked"
		msg = fmt.Sprintf("Task '%s' is blocked on human", event.Summary)
	default:
		title = "OpenKanban"
		msg = event.Summary
	}

	cmd := exec.Command("osascript", "-e",
		fmt.Sprintf(`display notification "%s" with title "%s" sound name "Glass"`,
			strings.ReplaceAll(msg, `"`, `\"`), strings.ReplaceAll(title, `"`, `\"`)))

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("osascript notification failed: %w", err)
	}
	return nil
}

func (n *macOSNotifier) IsAvailable() bool {
	cmd := exec.Command("osascript", "-e", "return 1")
	return cmd.Run() == nil
}

var _ Notifier = (*macOSNotifier)(nil)
