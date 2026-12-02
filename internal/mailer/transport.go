package mailer

import (
	"context"
	"fmt"
	"strings"

	"github.com/rs/zerolog"
)

// Address is the name and email of a sender.
type Address struct {
	Name    string
	Address string
}

// Attachment is a file attached to an outgoing email.
type Attachment struct {
	Filename string
	Data     []byte
}

// Message is a fully rendered email handed to a Transport for delivery.
type Message struct {
	From        Address
	To          string
	Cc          []string
	Bcc         []string
	ReplyTo     string
	Subject     string
	PlainBody   string
	HTMLBody    string
	Attachments []Attachment
	// Inline holds the images the HTML body references as "cid:" URLs.
	Inline []EmbeddedImage
	// MessageID is the Message-ID header without angle brackets. Empty lets the transport generate one.
	MessageID string
	// ListUnsubscribe adds the unsubscribe headers when set.
	ListUnsubscribe ListUnsubscribe
	// Headers holds further headers, already checked by the Mailer.
	Headers map[string]string
}

// ListUnsubscribe tells mail clients how a recipient unsubscribes from a kind of email (RFC 2369),
// which mailbox providers expect on bulk email.
type ListUnsubscribe struct {
	// Mailto is the address an unsubscribe request is mailed to.
	Mailto string
	// URL is the https address that unsubscribes the recipient.
	URL string
	// OneClick adds "List-Unsubscribe-Post: List-Unsubscribe=One-Click", so a mail client unsubscribes
	// with a single POST to URL without opening a page (RFC 8058). It requires URL.
	OneClick bool
}

// IsZero reports whether no unsubscribe method is set.
func (l ListUnsubscribe) IsZero() bool {
	return l.Mailto == "" && l.URL == ""
}

// header returns the value of the List-Unsubscribe header.
func (l ListUnsubscribe) header() string {
	var parts []string
	if l.Mailto != "" {
		parts = append(parts, "<mailto:"+l.Mailto+">")
	}
	if l.URL != "" {
		parts = append(parts, "<"+l.URL+">")
	}
	return strings.Join(parts, ", ")
}

// Transport delivers rendered messages.
type Transport interface {
	// Send delivers a single rendered message.
	Send(ctx context.Context, msg Message) error
}

// newTransport creates the Transport of WithTransport or, without one, the Transport of the configured Driver.
func newTransport(logger zerolog.Logger, options Options, s settings) (Transport, error) {
	if s.transport != nil {
		return s.transport, nil
	}

	switch options.Driver {
	case DriverLog:
		return newLogTransport(logger), nil
	case DriverSMTP:
		return newSMTPTransport(options)
	default:
		return nil, fmt.Errorf("mailer: unknown driver %q", options.Driver)
	}
}
