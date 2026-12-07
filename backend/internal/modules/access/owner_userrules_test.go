package access

import "testing"

// TestOwnerRulesHasUserRules: chỉ có giới hạn nhà cung cấp -> HasUserRules false; có luật theo người tạo -> true.
func TestOwnerRulesHasUserRules(t *testing.T) {
	if (ownerRules{ncc: &nccScope{}}).HasUserRules() {
		t.Error("chỉ có giới hạn nhà cung cấp mà HasUserRules = true")
	}
	r := ownerRules{by: map[string]map[string]mask{"b": {"sanpham#ghi_chu": actionBit["edit"]}}}
	if !r.HasUserRules() {
		t.Error("có luật theo người tạo mà HasUserRules = false")
	}
}
