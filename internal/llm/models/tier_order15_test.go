package models

import "testing"

func TestOrder15c_OpenAITierVersionComparison(t *testing.T) {
	cases := []struct {
		id       string
		name     string
		wantLeg  bool
		noLaunch bool
	}{
		{id: "gpt-6-luna", name: "GPT-6-Luna", wantLeg: false, noLaunch: true},
		{id: "gpt-5.6-luna", name: "GPT-5.6-Luna", wantLeg: false},
		{id: "gpt-4o", name: "GPT-4o", wantLeg: true},
		{id: "gpt-7-x", name: "GPT-7-X", wantLeg: false, noLaunch: true},
	}

	for _, tc := range cases {
		info := ModelTierInfo(Model{
			ID:       ModelID(tc.id),
			Name:     tc.name,
			APIModel: tc.id,
			Provider: ProviderOpenAI,
		})
		if info.Vendor != "OpenAI" {
			t.Errorf("%s: vendor = %q, want OpenAI", tc.id, info.Vendor)
		}
		if info.IsLegacy != tc.wantLeg {
			t.Errorf("%s: IsLegacy = %v, want %v", tc.id, info.IsLegacy, tc.wantLeg)
		}
		if tc.noLaunch && info.LaunchYM != "" {
			t.Errorf("%s: invented LaunchYM = %q, want empty", tc.id, info.LaunchYM)
		}
	}
}
