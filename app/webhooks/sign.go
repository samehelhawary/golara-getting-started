package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// SignatureHeader carries the signature: "t=<unix time>,v1=<hex>". The
// signature is the HMAC-SHA256, with the shared secret, of the time, a
// dot and the body: a receiver that knows the secret checks who sent it,
// that nothing changed on the way, and that it isn't an old one replayed.
const SignatureHeader = "Porter-Signature"

// DeliveryHeader carries TicketEvent.ID.
const DeliveryHeader = "Porter-Delivery"

// Tolerance is how old a signature may be before Verify refuses it.
const Tolerance = 5 * time.Minute

// Sign returns the header value for body, signed at t.
func Sign(secret string, t time.Time, body []byte) string {
	ts := strconv.FormatInt(t.Unix(), 10)
	return "t=" + ts + ",v1=" + mac(secret, ts, body)
}

// Verify checks a signature header against body, as a receiver does.
func Verify(secret, header string, body []byte, now time.Time) error {
	var ts, sig string
	for part := range strings.SplitSeq(header, ",") {
		k, v, _ := strings.Cut(strings.TrimSpace(part), "=")
		switch k {
		case "t":
			ts = v
		case "v1":
			sig = v
		}
	}
	unix, err := strconv.ParseInt(ts, 10, 64)
	if err != nil || sig == "" {
		return fmt.Errorf("webhooks: no signature")
	}
	if age := now.Sub(time.Unix(unix, 0)); age > Tolerance || age < -Tolerance {
		return fmt.Errorf("webhooks: the signature is %s old", age.Round(time.Second))
	}
	if !hmac.Equal([]byte(sig), []byte(mac(secret, ts, body))) {
		return fmt.Errorf("webhooks: the signature doesn't match")
	}
	return nil
}

func mac(secret, ts string, body []byte) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(ts + "."))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}
