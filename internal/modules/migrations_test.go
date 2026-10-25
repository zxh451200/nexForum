package modules

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	fileNameRe = regexp.MustCompile(`^(\d{3})_[a-z0-9_]+\.sql$`)
	forbidden  = regexp.MustCompile(`(?i)\b(insert\s+into|update\s+[a-z_]+\s+set|delete\s+from)\b`)
	tableRe    = regexp.MustCompile(`(?is)CREATE\s+TABLE\s+([a-z0-9_]+)\s*\((.*?)\);`)
)

// TestBusinessMigrationsConsistent 做三引擎一致性 + DDL 约定检查（无需数据库）：
//   - 三个引擎目录的编号集合完全一致；
//   - 迁移里不含 INSERT/UPDATE/DELETE（规范要求迁移只建表）；
//   - 每张表都有 id BIGINT、tenant_id、PRIMARY KEY。
func TestBusinessMigrationsConsistent(t *testing.T) {
	root := filepath.Join("..", "..", "migrations", "business")
	engines := []string{"postgres", "mysql", "mariadb"}

	sets := map[string]map[int]string{}
	for _, eng := range engines {
		dir := filepath.Join(root, eng)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}
		m := map[int]string{}
		for _, ent := range entries {
			if ent.IsDir() {
				continue
			}
			mm := fileNameRe.FindStringSubmatch(ent.Name())
			if mm == nil {
				t.Fatalf("%s/%s: 迁移文件名不符合 NNN_名.sql", eng, ent.Name())
			}
			n, _ := strconv.Atoi(mm[1])
			if m[n] != "" {
				t.Fatalf("%s: 编号 %03d 重复", eng, n)
			}
			m[n] = ent.Name()
		}
		sets[eng] = m
	}

	base := sets[engines[0]]
	for _, eng := range engines[1:] {
		if len(sets[eng]) != len(base) {
			t.Errorf("%s 有 %d 个迁移，%s 有 %d 个", eng, len(sets[eng]), engines[0], len(base))
		}
		for n, name := range base {
			if sets[eng][n] == "" {
				t.Errorf("%s 缺少编号 %03d（%s）", eng, n, name)
			}
		}
	}

	for _, eng := range engines {
		for n, name := range sets[eng] {
			data, err := os.ReadFile(filepath.Join(root, eng, name))
			if err != nil {
				t.Fatalf("read %s/%s: %v", eng, name, err)
			}
			sql := string(data)
			if loc := forbidden.FindString(sql); loc != "" {
				t.Errorf("%s/%s 含数据写语句 %q（迁移只允许建表）", eng, name, loc)
			}
			matches := tableRe.FindAllStringSubmatch(sql, -1)
			upper := strings.ToUpper(sql)
			// 允许：建表、改表，或只补索引的迁移（如唯一索引修复）。
			if len(matches) == 0 && !strings.Contains(upper, "ALTER TABLE") &&
				!strings.Contains(upper, "CREATE UNIQUE INDEX") && !strings.Contains(upper, "CREATE INDEX") {
				t.Errorf("%s/%s 既没有建表/改表，也没有索引语句", eng, name)
			}
			for _, mt := range matches {
				table, body := mt[1], strings.ToUpper(mt[2])
				if !strings.Contains(body, "ID BIGINT") {
					t.Errorf("%s/%s 表 %s 缺少 id BIGINT", eng, name, table)
				}
				if !strings.Contains(body, "TENANT_ID") {
					t.Errorf("%s/%s 表 %s 缺少 tenant_id（租户隔离）", eng, name, table)
				}
				if !strings.Contains(body, "PRIMARY KEY") {
					t.Errorf("%s/%s 表 %s 缺少 PRIMARY KEY", eng, name, table)
				}
			}
			_ = n
		}
	}
}
