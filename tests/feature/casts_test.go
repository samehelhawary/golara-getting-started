package feature

import (
	"regexp"
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestANewCustomerHasNoPhone(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Post("/tickets", map[string]any{
		"email": "new@example.com", "subject": "Where is my order?", "priority": "low",
		"message": "I ordered a bell two weeks ago.",
	}).AssertSessionHasNoErrors()

	// NULL, not "": a cast that is not a pointer would write an empty number.
	app.AssertDatabaseHas("customers", map[string]any{"email": "new@example.com", "phone": nil})
	app.AssertDatabaseHas("tickets", map[string]any{"subject": "Where is my order?", "status": "new", "priority": "low"})
}

func TestTheCustomerPageShowsTheCleanNumber(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")
	page := app.Get(ticketURL(t, app, "Front wheel arrived bent")).Body()
	customer := string(regexp.MustCompile(`/customers/\d+`).Find(page))
	app.Get(customer).AssertOk().AssertSee("+31 612 345 678").AssertDontSee("0031 6-12345678")
}

func TestAPriorityMustBeOneOfTheFour(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Post("/tickets", map[string]any{
		"email": "new@example.com", "subject": "Where is my order?", "priority": "someday",
		"message": "I ordered a bell two weeks ago.",
	}).AssertSessionHasErrors(map[string]string{"priority": "Choose one of the four."})
}
