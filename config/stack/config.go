package stack

import "github.com/crossplane/upjet/v2/pkg/config"

func Configure(p *config.Provider) {
	p.AddResourceConfigurator("spacelift_stack", func(r *config.Resource) {
		r.ShortGroup = "stack"
		r.References["space_id"] = config.Reference{
			TerraformName: "spacelift_space",
		}
		r.LateInitializer = config.LateInitializer{
			IgnoredFields: []string{"github_action_deploy"},
		}
	})

	p.AddResourceConfigurator("spacelift_stack_dependency", func(r *config.Resource) {
		r.ShortGroup = "stack"
		r.References["stack_id"] = config.Reference{
			TerraformName: "spacelift_stack",
		}
		r.References["depends_on_stack_id"] = config.Reference{
			TerraformName: "spacelift_stack",
		}
	})

	p.AddResourceConfigurator("spacelift_stack_dependency_reference", func(r *config.Resource) {
		r.ShortGroup = "stack"
		r.References["stack_dependency_id"] = config.Reference{
			TerraformName: "spacelift_stack_dependency",
		}
	})
}
