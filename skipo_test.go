package skipogo

import "testing"

func TestSkipoGO(t *testing.T) {
	app := NewSkipoApp("app1", "Kone")
	app.RegisterProvider("supabase", "db")
	if kind, ok := app.GetProvider("supabase"); !ok || kind != "db" {
		t.Fatal("RegisterProvider failed")
	}
	app.RegisterTool("echo", func(x string) string { return "echo:" + x })
	if got := app.RunTask("echo", "ok"); got != "echo:ok" {
		t.Fatalf("RunTask=%s", got)
	}
	if len(app.Traces()) != 1 || app.LayerCount() != 6 {
		t.Fatal("Traces or LayerCount failed")
	}
}
