package azm005_test // want `state migration CapybaraV1ToV2 has no test - add one named for its versions, such as TestAccCapybara_V1ToV2_<provider version>`

import "testing"

func TestAccCapybara_basic(t *testing.T) {}

func TestAccCapybara_V2ToV3_5420(t *testing.T) {} // want `TestAccCapybara_V2ToV3_5420 is in resource_test\.go - name the file for the versions it tests, ending _v2_to_v3_test\.go`
