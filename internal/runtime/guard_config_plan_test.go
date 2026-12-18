package runtime

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestGuardConfigurationPlanUsesOnlySelectedIdentities(t *testing.T) {
	ws, _, _ := guardPreparationFixture(t)
	path := filepath.Join(ws.Root, "beta", "bootstrap.yaml")
	data := []byte("appId: new-api\ncluster: test\nnamespaceName: application.yml\nip: apollo.test:8080\n")
	if err := os.WriteFile(path, data, 0600); err != nil { t.Fatal(err) }
	plan, err := PlanGuardConfigurationReads(ws, "test", []string{"beta"})
	if err != nil || len(plan) != 1 || plan[0].Service != "beta" || plan[0].Path != "/configs/new-api/test/application.yml?ip=127.0.0.1" || plan[0].Authority != "apollo.test:8080" { t.Fatalf("plan: %+v %v", plan, err) }
	actual, _ := os.ReadFile(path); if string(actual) != string(data) { t.Fatal("modified source") }
	if _, err := PlanGuardConfigurationReads(ws, "prod", []string{"beta"}); err == nil { t.Fatal("unknown environment") }
	if err := os.WriteFile(path, []byte("appId: ../secret\ncluster: test\nnamespaceName: application.yml\nip: apollo.test:8080\n"), 0600); err != nil { t.Fatal(err) }
	if _, err := PlanGuardConfigurationReads(ws, "test", []string{"beta"}); err == nil { t.Fatal("accepted path traversal") }
}

func TestGuardLocalBootstrapUsesWorkdirAndSkipsApollo(t *testing.T) {
	ws, _, output := guardPreparationFixture(t)
	service := ws.Manifest.Services["alpha"]
	service.Runner.Workdir = "go"
	ws.Manifest.Services["alpha"] = service
	dir := filepath.Join(ws.Root, "alpha")
	if err := os.WriteFile(filepath.Join(dir, "custom.yml"), []byte("local: true\n"), 0600); err != nil { t.Fatal(err) }
	write := func(value string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "bootstrap.yaml"), []byte("localConfigEnable: true\nlocalConfigPath: "+value+"\n"), 0600); err != nil { t.Fatal(err) }
	}
	write("../custom.yml")
	reads, err := PlanGuardConfigurationReads(ws, "test", []string{"alpha","beta"})
	if err != nil || len(reads)!=2 || !reads[0].Local || reads[0].Authority!="" || reads[1].Local { t.Fatalf("mixed sources: %v %v",reads,err) }
	out, err := PrepareGuardConfigurations(context.Background(),ws,"test",[]string{"alpha"},t.TempDir(),output)
	if err != nil { t.Fatal(err) }
	got, err := os.ReadFile(filepath.Join(out,"configs","alpha","application.yaml"))
	if err != nil || string(got)!="local: true\n" { t.Fatalf("wrong local output: %q %v",got,err) }
	for _,path := range []string{"../../beta/application.yaml","../missing.yml","/outside.yaml","","../bootstrap.yaml"} {
		write(path)
		if _, err := PlanGuardConfigurationReads(ws,"test",[]string{"alpha"}); err==nil { t.Fatalf("accepted %q",path) }
	}
}
