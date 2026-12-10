package config

const (
	SyncConfigFileName = ".sygkro.sync.yaml"
)

type SyncConfig struct {
	Path   string            `yaml:"-"` // ignore when serializing
	Source SourceConfig      `yaml:"source"`
	Inputs map[string]string `yaml:"inputs"`
}

type SourceConfig struct {
	TemplatePath string `yaml:"template_path"`
	// TemplateDirectory is the directory of the template inside the
	// repository at TemplatePath, with "/" separators. It is empty when the
	// template is at the root of the repository.
	TemplateDirectory   string `yaml:"template_directory,omitempty"`
	TemplateName        string `yaml:"template_name"`
	TemplateVersion     string `yaml:"template_version"`
	TemplateTrackingRef string `yaml:"template_tracking_ref"`
	// TemplateVersionRange, when set, makes the project follow the template's
	// version tags instead of a branch: each sync moves to the highest
	// version that satisfies the range, and TemplateTrackingRef records the
	// tag that was chosen.
	TemplateVersionRange string `yaml:"template_version_range,omitempty"`
}

func (s *SyncConfig) Write(path string) error {
	return WriteYAML(path, s)
}

func ReadSyncConfig(path string) (*SyncConfig, error) {
	syncConfig := &SyncConfig{}
	err := ReadYAML(path, syncConfig)

	syncConfig.Path = path

	if err != nil {
		return nil, err
	}

	return syncConfig, nil
}
