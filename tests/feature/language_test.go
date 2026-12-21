package feature

import (
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

// A customer who chose Arabic gets the form in Arabic, read from the
// right, with the promises in Arabic's plural forms and digits.
func TestTheFormInArabic(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.WithCookie("lang", "ar").Get("/tickets/create").AssertOk().
		AssertSeeHTML(`<html lang="ar" dir="rtl">`).
		AssertSee("أرسل تذكرة", "ما مدى الاستعجال؟").
		// 2, 8, 10 and 30 working hours, with 10-hour days (episode 64).
		AssertSee("ساعتان", "٨ ساعات", "يوم عمل واحد", "٣ أيام عمل")
}

// Without a choice, the browser's language decides; English otherwise.
func TestTheBrowsersLanguage(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.WithHeader("Accept-Language", "ar-EG,ar;q=0.9,en;q=0.8").Get("/tickets/create").AssertSeeHTML(`dir="rtl"`)

	app = gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.WithHeader("Accept-Language", "fr-FR,fr;q=0.9").Get("/tickets/create").
		AssertSeeHTML(`<html lang="en" dir="ltr">`).AssertSee("How urgent is it?", "2 hours", "1 working day", "3 working days")
}

// The switch in the header keeps the choice in a cookie, and goes back.
func TestTheLanguageSwitch(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.From("/tickets/create").Get("/language/ar").AssertRedirect("/tickets/create").AssertCookie("lang", "ar")
	app.Get("/language/fr").AssertNotFound()
}

// The form's mistakes, in Arabic: the messages come from
// lang/ar/validation.json. An Arabic subject is not "shouting": Arabic has
// no small letters.
func TestTheMistakesInArabic(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.WithCookie("lang", "ar").From("/tickets/create").Post("/tickets", map[string]string{
		"subject": "الفرامل الأمامية لا تعمل", "message": "قصير",
	}).AssertSessionHasErrors(map[string]any{
		"email":    "أخبرنا إلى أين نرسل الرد.",
		"message":  "أخبرنا بما حدث، في ١٠ أحرف على الأقل.",
		"priority": "اختر مدى الاستعجال.",
	}).AssertSessionDoesntHaveErrors("subject")

	// A subject in capitals: the message names the field in Arabic.
	app.WithCookie("lang", "ar").From("/tickets/create").Post("/tickets", map[string]string{"subject": "BRAKES DO NOT WORK"}).
		AssertSessionHasErrors(map[string]any{"subject": "من فضلك اكتب الموضوع دون أحرف كبيرة فقط. نحن نقرأ كل تذكرة."})
}
