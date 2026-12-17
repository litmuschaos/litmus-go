package helper

import (
	"os/exec"
	"strings"
	"testing"
)

func TestWaitForInterceptorsReportsTargetAndOutput(t *testing.T) {
	targets := []targetDetails{
		{Name: "first", Namespace: "namespace-a", TargetContainer: "container-a"},
		{Name: "second", Namespace: "namespace-b", TargetContainer: "container-b"},
		{Name: "successful", Namespace: "namespace-c", TargetContainer: "container-c"},
	}
	commands := []*exec.Cmd{
		exec.Command("/bin/sh", "-c", "printf first-stdout; printf first-stderr >&2; exit 1"),
		exec.Command("/bin/sh", "-c", "printf second-error >&2; exit 2"),
		exec.Command("/bin/sh", "-c", "printf successful-output"),
	}
	for index := range targets {
		if err := startInterceptor(commands[index], &targets[index], "helper"); err != nil {
			t.Fatalf("start target %d: %v", index, err)
		}
	}
	err := waitForInterceptors(targets)
	if err == nil {
		t.Fatal("expected interceptor failures")
	}
	message := err.Error()
	for _, expected := range []string{"first", "namespace-a", "container-a", "exit status 1", "first-stdout", "first-stderr", "second", "namespace-b", "container-b", "exit status 2", "second-error"} {
		if !strings.Contains(message, expected) {
			t.Errorf("missing %q in %q", expected, message)
		}
	}
	if strings.Contains(message, "successful-output") || strings.Contains(message, "namespace-c") {
		t.Errorf("successful target output was included: %s", message)
	}
}

func TestStartInterceptorReportsStartError(t *testing.T) {
	target := targetDetails{Name: "target", Namespace: "namespace"}
	err := startInterceptor(exec.Command("/nonexistent/dns-interceptor"), &target, "helper")
	if err == nil || !strings.Contains(err.Error(), "failed to start dns interceptor") || !strings.Contains(err.Error(), "/nonexistent/dns-interceptor") {
		t.Fatalf("expected command start error, got %v", err)
	}
}

func TestInterceptorOutputIsBounded(t *testing.T) {
	var output interceptorOutput
	for _, chunk := range []string{strings.Repeat("a", maxInterceptorOutput-1), "bc"} {
		written, err := output.Write([]byte(chunk))
		if err != nil || written != len(chunk) {
			t.Fatalf("Write returned %d, %v", written, err)
		}
	}
	if string(output.data) != strings.Repeat("a", maxInterceptorOutput-2)+"bc" {
		t.Fatal("output did not retain the bounded tail across writes")
	}
	if _, err := output.Write([]byte(strings.Repeat("d", maxInterceptorOutput+2))); err != nil {
		t.Fatal(err)
	}
	if len(output.data) != maxInterceptorOutput || string(output.data) != strings.Repeat("d", maxInterceptorOutput) {
		t.Fatal("output did not retain the bounded tail")
	}
	if !strings.HasPrefix(output.String(), "[earlier output truncated] ") {
		t.Fatal("truncated output is not marked")
	}
}
