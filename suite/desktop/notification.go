package desktop

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

type notificationRequest struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type notificationIdentity struct {
	appID string
	name  string
}

type notificationSender func(context.Context, notificationIdentity, notificationRequest, func()) error

func (d *Desktop) showNotification(ctx context.Context, request notificationRequest) error {
	if request.ID == "" || request.Title == "" {
		return errors.New("desktop notification requires an ID and a title")
	}
	appID := d.options.ID
	if resolve := d.options.Notifications.AppID; resolve != nil {
		appID = resolve(request.ID)
	}
	name := d.options.Name
	if name == "" {
		name = appID
	}
	if appID == "" {
		return errors.New("desktop notification requires an app ID")
	}
	for _, value := range []string{appID, name, request.ID, request.Title, request.Body} {
		if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
			return errors.New("desktop notification fields must be UTF-8 without NUL")
		}
	}
	var onClick func()
	if click := d.options.Notifications.Click; click != nil {
		onClick = func() {
			if d.lifetime.Err() == nil {
				click(appID, request.ID)
			}
		}
	}
	return d.notify(ctx, notificationIdentity{appID: appID, name: name}, request, onClick)
}
