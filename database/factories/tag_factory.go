package factories

import (
	"github.com/samehelhawary/golara-framework/database/strata/factory"

	"helpdesk/app/models"
)

// TagWords are the tags of the shop, one per model of a ForEachSequence.
var TagWords = []string{"refund", "wheels", "brakes", "delivery", "sizing", "warranty", "e-bike", "invoice"}

// TagFactory makes tags; give it ForEachSequence over TagWords for the
// shop's set.
var TagFactory = factory.New(func(f *factory.F) *models.Tag {
	return &models.Tag{Name: f.Word()}
})
