// Package acceptance is a minimal stub of the provider's internal/acceptance for the analyzer tests.
package acceptance

import "testing"

type TestCheckFunc func() error

type TestStep struct {
	Config            string
	Check             TestCheckFunc
	ImportState       bool
	ImportStateVerify bool
	PlanOnly          bool
	ExpectError       any
}

type TestData struct {
	ResourceName  string
	RandomInteger int
}

func BuildTestData(t *testing.T, resourceType, label string) TestData { return TestData{} }

func ComposeTestCheckFunc(checks ...TestCheckFunc) TestCheckFunc { return nil }

func (TestData) ResourceTest(t *testing.T, r any, steps []TestStep) {}

func (TestData) DataSourceTest(t *testing.T, steps []TestStep) {}

func (TestData) DataSourceTestInSequence(t *testing.T, steps []TestStep) {}

func (TestData) ImportStep(ignore ...string) TestStep { return TestStep{} }

func (TestData) RequiresImportErrorStep(config func(TestData) string) TestStep { return TestStep{} }
