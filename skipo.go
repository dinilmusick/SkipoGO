package skipogo

type SkipoApp struct {
	ID        string
	Name      string
	providers map[string]string
	tools     map[string]func(string) string
	traces    []string
}

func NewSkipoApp(id, name string) *SkipoApp {
	return &SkipoApp{
		ID:        id,
		Name:      name,
		providers: map[string]string{},
		tools:     map[string]func(string) string{},
	}
}

func (s *SkipoApp) RegisterProvider(name, kind string)         { s.providers[name] = kind }
func (s *SkipoApp) GetProvider(name string) (string, bool)     { k, ok := s.providers[name]; return k, ok }
func (s *SkipoApp) RegisterTool(name string, fn func(string) string) { s.tools[name] = fn }
func (s *SkipoApp) RunTask(name, arg string) string {
	s.traces = append(s.traces, "call:"+name)
	return s.tools[name](arg)
}
func (s *SkipoApp) Traces() []string { return s.traces }
func (s *SkipoApp) LayerCount() int  { return 6 }
