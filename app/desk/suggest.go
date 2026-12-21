package desk

import (
	"context"
	"math/rand/v2"
	"strings"
	"unicode"

	"github.com/samehelhawary/golara-framework/feature"

	"helpdesk/app/models"
)

// SuggestedReplies is the feature flag of suggested replies (episode 68):
// on for about one agent in ten at first, then for whom managers choose.
const SuggestedReplies = "suggested-replies"

// DefineFeatures defines the desk's feature flags.
func DefineFeatures(f *feature.Manager) {
	// An agent's first check decides, and the database keeps the answer:
	// the same agent gets the same answer on every page and every server.
	// Customers never get it.
	f.Define(SuggestedReplies, feature.Func(func(ctx context.Context, u *models.User) bool {
		return u.IsStaff() && rand.IntN(10) == 0
	}))
}

// suggestion is a reply for tickets whose subject has one of its words.
type suggestion struct {
	words []string
	text  string
}

var suggestions = []suggestion{
	{[]string{"bent", "damaged", "broken", "arrived", "parcel", "box"}, "I'm sorry it arrived like this. Could you send a photo of the damage, and one of the box? We send a replacement as soon as we see them. This is what to do with the rest of the parcel: /help/damaged-parcel"},
	{[]string{"return", "refund", "back", "money"}, "You can send it back within 30 days, if it hasn't been ridden. This page has the steps and the address: /help/returns"},
	{[]string{"size", "frame", "tall", "fit", "small", "big"}, "The right frame depends on your inside leg more than on your height. Measure it, and the table here gives the size: /help/frame-size"},
	{[]string{"squeak", "squeaks", "creak", "creaks", "rattle", "rattles", "noise", "click"}, "A noise like this usually needs a small adjustment. When do you hear it: when you pedal, brake or ride over bumps? A short video helps us a lot."},
	{[]string{"brake", "brakes", "cable"}, "Please don't ride it until the brakes work as they should. Could you tell us if the lever feels soft, or if it stops but makes a noise?"},
	{[]string{"tyre", "tire", "flat", "puncture", "tube"}, "Sorry about the flat. Is it the front or the back wheel, and does it go flat in hours or days? A slow leak is usually the valve."},
	{[]string{"chain", "gears", "gear", "shift", "shifting", "pedal"}, "This is usually the gears needing a small adjustment after the first rides. Which gears does it happen in?"},
}

// Suggest is up to three replies for a ticket: the ones whose words its
// subject has, then a general one.
func Suggest(t *models.Ticket) []string {
	words := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(t.Subject), func(r rune) bool { return !unicode.IsLetter(r) }) {
		words[w] = true
	}
	var out []string
	for _, s := range suggestions {
		for _, w := range s.words {
			if words[w] {
				out = append(out, s.text)
				break
			}
		}
		if len(out) == 2 {
			break
		}
	}
	return append(out, "Thanks for writing to us. I'm looking into it now, and I'll answer you today.")
}
