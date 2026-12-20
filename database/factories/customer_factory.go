package factories

import (
	"github.com/samehelhawary/golara-framework/database/strata/factory"

	"helpdesk/app/models"
)

// CustomerFactory makes customers with a unique address at example.com.
var CustomerFactory = factory.New(func(f *factory.F) *models.Customer {
	return &models.Customer{Name: f.Name(), Email: safeEmail(f)}
})
