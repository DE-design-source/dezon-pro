package specs

import _ "embed"

// Ngành Cửa nội thất (khoá "cua", đề mục 3.2.8.2, chỉ bản Go): dữ liệu từ js/cua-spec.js, sinh bằng gen-specs.js.
// Không có hàm riêng: chuanHM / hmOf / labelsOf / optsOf / isReq / dong dùng chung của *Spec.
// Khối riêng của HM: "bt" = trục biến thể (CUA.HMList(hm, "bt")); ALIAS = tiêu đề file mẫu An Cường -> nhãn (qscore.canonHeads).

//go:embed data/cua.json
var cuaJSON []byte

// CUA: Cửa nội thất (hạng mục Cửa nội thất, Phụ kiện cửa).
var CUA = load("cua", cuaJSON)
