// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)

package artifact

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBuildMavenClientSetupTabs(t *testing.T) {
	const (
		repositoryURL = "https://gitfox.example.com/maven/space1/maven-releases/"
		hostname      = "gitfox.example.com"
		serverID      = "maven-space1-maven-releases"
	)
	setup := buildMavenClientSetup(repositoryURL, hostname, serverID)

	if setup.RepositoryURL != repositoryURL {
		t.Fatalf("repository URL = %q", setup.RepositoryURL)
	}
	if setup.ServerID != serverID {
		t.Fatalf("server ID = %q, want %q", setup.ServerID, serverID)
	}
	serverIDElement := "<id>" + serverID + "</id>"
	if !strings.Contains(setup.SettingsXML, serverIDElement) {
		t.Fatalf("settings XML does not contain server ID %q: %q", serverID, setup.SettingsXML)
	}
	if got := strings.Count(setup.DistributionManagement, serverIDElement); got != 2 {
		t.Fatalf("distribution management server ID count = %d, want 2", got)
	}
	if len(setup.Tabs) != 1 {
		t.Fatalf("tabs = %d, want 1", len(setup.Tabs))
	}

	wantTabs := []struct {
		key   string
		label string
	}{
		{key: "maven", label: "Maven"},
	}
	for i, want := range wantTabs {
		tab := setup.Tabs[i]
		if tab.Key != want.key || tab.Label != want.label {
			t.Fatalf("tab %d = %q/%q, want %q/%q", i, tab.Key, tab.Label, want.key, want.label)
		}
		if tab.Pull.Command == "" || tab.Push.Command == "" {
			t.Fatalf("tab %q is missing pull or push command: %+v", tab.Label, tab)
		}
		if tab.Pull.Configuration == "" || tab.Push.Configuration == "" {
			t.Fatalf("tab %q is missing pull or push configuration: %+v", tab.Label, tab)
		}
	}

	mavenTab := setup.Tabs[0]
	if !strings.Contains(mavenTab.Pull.Configuration, "<repositories>") {
		t.Fatalf("Maven pull config = %q", mavenTab.Pull.Configuration)
	}
	if !strings.Contains(mavenTab.Push.Configuration, "<distributionManagement>") {
		t.Fatalf("Maven push config = %q", mavenTab.Push.Configuration)
	}

	payload, err := json.Marshal(setup)
	if err != nil {
		t.Fatalf("marshal Maven client setup: %v", err)
	}
	if strings.Contains(strings.ToLower(string(payload)), "gradle") {
		t.Fatalf("Maven client setup still contains Gradle data: %s", payload)
	}
}
