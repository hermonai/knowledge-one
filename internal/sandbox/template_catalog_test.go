package sandbox

import "testing"

func TestIsStandardTemplateRecognizesProviderScopedName(t *testing.T) {
	for _, name := range []string{"knowledge-one", "team/knowledge-one", "project-b89e/knowledge-one"} {
		if !isStandardTemplate(name) {
			t.Fatalf("expected %q to identify the Hermon Knowledge One standard template", name)
		}
	}
	if isStandardTemplate("knowledge-one-custom") {
		t.Fatal("custom template must not be treated as the standard template")
	}
	if isStandardTemplate(DesktopTemplateName) {
		t.Fatal("the desktop sibling must not be classified as the CLI standard template")
	}
}

func TestIsDesktopTemplateRecognizesProviderScopedName(t *testing.T) {
	for _, name := range []string{"knowledge-one-desktop", "team/knowledge-one-desktop", "project-b89e/knowledge-one-Desktop"} {
		if !isDesktopTemplate(name) {
			t.Fatalf("expected %q to identify the Hermon Knowledge One desktop template", name)
		}
	}
	if isDesktopTemplate("knowledge-one") {
		t.Fatal("the CLI template must not be classified as desktop")
	}
	if isDesktopTemplate("knowledge-one-desktop-custom") {
		t.Fatal("a similarly prefixed custom name must not be the desktop template")
	}
}

func TestClassifyKnowledgeOneTemplatePrefersNameOverImage(t *testing.T) {
	standard, desktop := classifyKnowledgeOneTemplate(DesktopTemplateName, DefaultDockerImage)
	if standard || !desktop {
		t.Fatalf(
			"named desktop template must be desktop even if the image repo matches CLI, got standard=%v desktop=%v",
			standard, desktop,
		)
	}
	standard, desktop = classifyKnowledgeOneTemplate(StandardTemplateName, DefaultDesktopDockerImage)
	if !standard || desktop {
		t.Fatalf(
			"named CLI template must stay CLI even if the image tag is desktop, got standard=%v desktop=%v",
			standard, desktop,
		)
	}
}

func TestClassifyKnowledgeOneTemplateNamelessImageUsesTag(t *testing.T) {
	standard, desktop := classifyKnowledgeOneTemplate("", DefaultDockerImage)
	if !standard || desktop {
		t.Fatalf("CLI image with no name must be standard, got standard=%v desktop=%v", standard, desktop)
	}
	standard, desktop = classifyKnowledgeOneTemplate("", DefaultDesktopDockerImage)
	if standard || !desktop {
		t.Fatalf("desktop image with no name must be desktop, got standard=%v desktop=%v", standard, desktop)
	}
	standard, desktop = classifyKnowledgeOneTemplate("", DefaultCubeDesktopTemplateImage)
	if standard || !desktop {
		t.Fatalf("Cube desktop image with no name must be desktop, got standard=%v desktop=%v", standard, desktop)
	}
}
