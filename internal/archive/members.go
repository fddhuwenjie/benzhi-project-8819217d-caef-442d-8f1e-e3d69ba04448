package archive

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

const maxArchiveMemberBytes int64 = 64 << 20

var requiredMembers = map[string]bool{"case.json": true, "events.json": true, "manifest.json": true}

func (a *Archiver) validateStructure(caseID string) []string {
	differences := []string{}
	dir := filepath.Join(a.root, caseID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{"证据包目录无法读取"}
	}
	seen := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if !requiredMembers[name] {
			differences = append(differences, fmt.Sprintf("存在未登记成员 %s", name))
			continue
		}
		seen[name] = true
		info, err := entry.Info()
		if err != nil {
			differences = append(differences, fmt.Sprintf("成员 %s 无法检查", name))
			continue
		}
		if !info.Mode().IsRegular() {
			differences = append(differences, fmt.Sprintf("成员 %s 不是常规文件", name))
		}
		if info.Size() > maxArchiveMemberBytes {
			differences = append(differences, fmt.Sprintf("成员 %s 超过大小限制", name))
		}
	}
	for name := range requiredMembers {
		if !seen[name] {
			differences = append(differences, fmt.Sprintf("缺少成员 %s", name))
		}
	}
	sort.Strings(differences)
	return differences
}
