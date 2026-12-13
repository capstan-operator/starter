package feature_test

import (
	"testing"

	"app/bootstrap"
	"app/tests"
)

func TestAboutPrintsTheNameAndTheGroup(t *testing.T) {
	options := bootstrap.Options()
	cluster := tests.New(t)

	cluster.Operator().Command("about").
		AssertSuccess().
		AssertRow("Name", options.Name).
		AssertRow("Group", options.Group)
}
