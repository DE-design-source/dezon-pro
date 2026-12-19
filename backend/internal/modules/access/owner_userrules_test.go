package access

import "testing"

// TestOwnerRulesHasUserRules: chỉ có giới hạn thương hiệu -> HasUserRules false; có luật theo người tạo -> true.
func TestOwnerRulesHasUserRules(t *testing.T) {
	if (ownerRules{brand: &brandScope{}}).HasUserRules() {
		t.Error("chỉ có giới hạn thương hiệu mà HasUserRules = true")
	}
	r := ownerRules{by: map[string]map[string]mask{"b": {"sanpham#ghi_chu": actionBit["edit"]}}}
	if !r.HasUserRules() {
		t.Error("có luật theo người tạo mà HasUserRules = false")
	}
}
