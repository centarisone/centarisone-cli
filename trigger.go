package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const (
	fixtureEventID   = "evt_01example"
	fixtureSessionID = "ses_01example"
	fixtureEmail     = "user@example.com"
	signatureHeader  = "Centaris-Signature"
)

var knownEventTypes = []string{"session.created", "session.revoked"}

func newTriggerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "trigger <event_type>",
		Short: "POST a signed fixture webhook",
		Args:  cobra.ExactArgs(1),
		RunE:  runTrigger,
	}
	cmd.Flags().String("forward-to", "", "URL that receives the fixture POST")
	_ = cmd.MarkFlagRequired("forward-to")
	return cmd
}

func runTrigger(cmd *cobra.Command, args []string) error {
	eventType := args[0]
	if !knownEvent(eventType) {
		return fmt.Errorf("unknown event type %q\nknown types: %s", eventType, strings.Join(knownEventTypes, ", "))
	}

	forwardTo, _ := cmd.Flags().GetString("forward-to")
	settings, err := resolve(profileName(cmd))
	if err != nil {
		return err
	}
	if settings.WebhookSecret == "" {
		return fmt.Errorf("webhook secret is missing; set it with centaris login or CENTARIS_WEBHOOK_SECRET")
	}

	body, err := fixtureBody(eventType)
	if err != nil {
		return err
	}
	stamp := time.Now().Unix()
	header := signatureHeaderValue(stamp, body, settings.WebhookSecret)

	req, err := http.NewRequestWithContext(cmd.Context(), http.MethodPost, forwardTo, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("centaris: trigger request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(signatureHeader, header)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("centaris: trigger post: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("forward failed: status %d", resp.StatusCode)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "triggered %s\n", eventType)
	return nil
}

func knownEvent(eventType string) bool {
	for _, name := range knownEventTypes {
		if name == eventType {
			return true
		}
	}
	return false
}

type fixture struct {
	ID   string      `json:"id"`
	Type string      `json:"type"`
	Data sessionBody `json:"data"`
}

type sessionBody struct {
	Object    string `json:"object"`
	ID        string `json:"id"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at"`
}

func fixtureBody(eventType string) ([]byte, error) {
	body, err := json.Marshal(fixture{
		ID:   fixtureEventID,
		Type: eventType,
		Data: sessionBody{
			Object:    "session",
			ID:        fixtureSessionID,
			Email:     fixtureEmail,
			CreatedAt: "2026-12-10T00:00:00Z",
			ExpiresAt: "2026-12-11T00:00:00Z",
		},
	})
	if err != nil {
		return nil, fmt.Errorf("centaris: encode fixture: %w", err)
	}
	return body, nil
}

// signatureHeaderValue is `t=<unix>,v1=<hex>`. The digest is HMAC-SHA256 of
// `<unix>.<raw body>` with the webhook secret, the bytes ConstructEvent checks.
func signatureHeaderValue(unix int64, body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(unix, 10)))
	mac.Write([]byte("."))
	mac.Write(body)
	return fmt.Sprintf("t=%d,v1=%s", unix, hex.EncodeToString(mac.Sum(nil)))
}
