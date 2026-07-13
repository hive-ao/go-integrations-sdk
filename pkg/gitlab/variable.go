// @author Seok Kyun. Choi.
// @since 2026-07-13
package gitlab

import (
	"fmt"
	"net/http"

	"github.com/xanzy/go-gitlab"
)

// VariableInput describes a GitLab project CI/CD variable to apply.
// VariableType is one of env_var (default, empty string) or file.
type VariableInput struct {
	Key          string
	Value        string
	Protected    bool
	Masked       bool
	VariableType string
}

// ApplyVariables creates or updates project CI/CD variables matched by Key.
// Existing variables whose value and flags already match the desired state
// are left untouched.
func ApplyVariables(client *gitlab.Client, projectID int, vars []VariableInput) error {
	for _, v := range vars {
		varType := gitlab.EnvVariableType
		if v.VariableType == "file" {
			varType = gitlab.FileVariableType
		}

		existing, resp, err := client.ProjectVariables.GetVariable(projectID, v.Key, nil)
		if err != nil && (resp == nil || resp.StatusCode != http.StatusNotFound) {
			return fmt.Errorf("변수를 조회할 수 없습니다 (%s): %w", v.Key, err)
		}

		if resp != nil && resp.StatusCode == http.StatusOK && existing != nil {
			if existing.Value == v.Value && existing.Protected == v.Protected &&
				existing.Masked == v.Masked && existing.VariableType == varType {
				continue
			}
			opt := &gitlab.UpdateProjectVariableOptions{
				Value:        gitlab.Ptr(v.Value),
				Protected:    gitlab.Ptr(v.Protected),
				Masked:       gitlab.Ptr(v.Masked),
				VariableType: &varType,
			}
			if _, _, err := client.ProjectVariables.UpdateVariable(projectID, v.Key, opt); err != nil {
				return fmt.Errorf("변수를 갱신할 수 없습니다 (%s): %w", v.Key, err)
			}
			continue
		}

		opt := &gitlab.CreateProjectVariableOptions{
			Key:          gitlab.Ptr(v.Key),
			Value:        gitlab.Ptr(v.Value),
			Protected:    gitlab.Ptr(v.Protected),
			Masked:       gitlab.Ptr(v.Masked),
			VariableType: &varType,
		}
		if _, _, err := client.ProjectVariables.CreateVariable(projectID, opt); err != nil {
			return fmt.Errorf("변수를 생성할 수 없습니다 (%s): %w", v.Key, err)
		}
	}
	return nil
}
