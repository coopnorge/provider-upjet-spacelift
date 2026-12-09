package mountedfile

import "github.com/crossplane/upjet/v2/pkg/config"

func Configure(p *config.Provider) {
	p.AddResourceConfigurator("spacelift_mounted_file", func(r *config.Resource) {
		r.ShortGroup = "mountedfile"
		r.Kind = "MountedFile"
		r.References["context_id"] = config.Reference{
			TerraformName: "spacelift_context",
		}
		r.References["stack_id"] = config.Reference{
			TerraformName: "spacelift_stack",
		}
		r.References["module_id"] = config.Reference{
			TerraformName: "spacelift_module",
		}
	})
}
