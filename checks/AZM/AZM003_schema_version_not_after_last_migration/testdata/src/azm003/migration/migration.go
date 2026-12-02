package migration

type CapybaraV0ToV1 struct{}

func (CapybaraV0ToV1) UpgradeFunc() {}

type CapybaraV1ToV2 struct{}

func (CapybaraV1ToV2) UpgradeFunc() {}

type CapybaraV2ToV3 struct{}

func (CapybaraV2ToV3) UpgradeFunc() {}

// the to between the versions may be written small
type OtterV1toV2 struct{}

func (OtterV1toV2) UpgradeFunc() {}

type Legacy struct{}

func (Legacy) UpgradeFunc() {}
