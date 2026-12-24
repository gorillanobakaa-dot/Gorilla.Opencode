package config

import "github.com/opencode-ai/opencode/internal/words"

// The words a person reads on a /settings row, in their language (G17.50).
// The ID, the Name and every value written in the settings file stay English;
// only what is shown comes through these.

func (s Setting) NameT() string { return words.T("set."+s.ID+".name", s.Name) }

func (s Setting) LaymanT() string { return words.T("set."+s.ID+".layman", s.Layman) }

func (s Setting) WhenOnT() string { return words.T("set."+s.ID+".on", s.WhenOn) }

func (s Setting) WhenOffT() string { return words.T("set."+s.ID+".off", s.WhenOff) }

func (s Setting) ReadOnlyWhyT() string { return words.T("set."+s.ID+".why", s.ReadOnlyWhy) }

func (s Setting) UnitT() string { return words.T("unit."+s.Unit, s.Unit) }

func (g SettingGroup) T() string { return words.T("group."+string(g), string(g)) }
