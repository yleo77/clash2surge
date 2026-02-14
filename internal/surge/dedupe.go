package surge

import (
	"fmt"

	"clash2surge/internal/model"
)

// EnsureUniqueNames appends -2, -3... when duplicate names appear.
func EnsureUniqueNames(nodes []model.Node) []model.Node {
	result := make([]model.Node, len(nodes))
	copy(result, nodes)

	seen := make(map[string]int, len(result))
	for i := range result {
		name := result[i].Name
		count := seen[name]
		if count > 0 {
			result[i].Name = fmt.Sprintf("%s-%d", name, count+1)
		}
		seen[name] = count + 1
	}
	return result
}
