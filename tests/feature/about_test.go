package feature_test

import (
	"testing"

	"app/tests"
)

func TestAboutPrintsTheNameAndTheGroup(t *testing.T) {
	cluster := tests.New(t)

	cluster.Operator().Command("about").
		AssertSuccess().
		AssertRow("Name", "app").
		AssertRow("Group", "app.example.com")
}
