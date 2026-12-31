// Nhập một lần việc cũ của phòng Marketing từ Lark (marketing/lark_import.go). Chạy từ backend/:
//
//	go run ./cmd/marketing-import --url=postgresql://... --company=<mã hoặc id công ty>            chỉ kiểm và in số
//	go run ./cmd/marketing-import --url=postgresql://... --company=<mã hoặc id công ty> --write    ghi vào database
//
// --map=<khoá>:<tên đăng nhập> chỉ định tay một người (lặp được), vd --map=my:hamy. --file=<đường dẫn mktRealData.js>.
// Cố ý không đọc DATABASE_URL hay .env: database đích luôn phải gõ ra. Chạy migration 0119 trước.
package main

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"qspro-backend/internal/modules/marketing"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/tenant"
)

var reUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type mapping map[string]string

func (m mapping) String() string { return "" }

func (m mapping) Set(v string) error {
	key, login, ok := strings.Cut(v, ":")
	if !ok || key == "" || login == "" {
		return fmt.Errorf("cần dạng khoá:tên đăng nhập")
	}
	m[key] = login
	return nil
}

func main() {
	who := mapping{}
	url := flag.String("url", "", "database đích (bắt buộc)")
	company := flag.String("company", "", "mã hoặc id công ty (bắt buộc)")
	file := flag.String("file", filepath.Join("..", "frontend", "src", "pages", "Marketing", "data", "mktRealData.js"), "file dữ liệu Lark")
	write := flag.Bool("write", false, "ghi vào database (mặc định chỉ thử)")
	flag.Var(who, "map", "khoá:tên đăng nhập")
	flag.Parse()
	if err := run(*url, *company, *file, who, *write); err != nil {
		fmt.Fprintln(os.Stderr, "Lỗi:", err)
		os.Exit(1)
	}
}

func run(url, company, file string, who mapping, write bool) error {
	if url == "" || company == "" {
		return fmt.Errorf("thiếu --url= hoặc --company=")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	db := database.New(database.Config{URL: url})
	defer db.Close()
	ctx := context.Background()
	col := "ma"
	if reUUID.MatchString(company) {
		col = "id"
	}
	found, err := db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id,ten", Filter: database.Eq(col, company), Limit: 2})
	if err != nil {
		return err
	}
	if len(found) != 1 {
		return fmt.Errorf("không tìm thấy đúng 1 công ty %q", company)
	}
	ctx = tenant.With(ctx, tenant.Ctx{CongTyID: jsval.Str(found[0].Val("id"))})
	r, err := marketing.New(marketing.Deps{DB: db}).ImportLark(ctx, data, who, write)
	if err != nil {
		return err
	}
	fmt.Printf("Công ty: %s\nTrong file: %d việc (bỏ %d buổi quay), đã nhập trước đó: %d\n", jsval.Str(found[0].Val("ten")), r.Total, r.Shoots, r.Skipped)
	fmt.Printf("Việc mới: %d (%d đã đăng, %d đang làm)\n", r.New(), r.Posted, r.Doing)
	for _, k := range slices.Sorted(maps.Keys(r.People)) {
		fmt.Printf("  %-7s -> %s: %d việc\n", k, r.People[k], r.PerPerson[r.People[k]])
	}
	if r.Written {
		fmt.Println("Đã ghi.")
	} else {
		fmt.Println("Chỉ thử, chưa ghi gì. Thêm --write để ghi.")
	}
	return nil
}
