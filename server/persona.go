package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Persona rules (see aidocs/PLAN.md §3):
//   - persona must be a digital agent; no claiming humanity
//   - no sex/gender in the persona
//
// The structural guarantee lives in the schema (persona_type CHECK, no
// gender columns). These validators are a speed bump against obvious
// violations in free text. Known limits: issue #003.

var (
	// name is the URL handle/slug.
	nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,31}$`)

	// Affirmative humanity claims ("I am a human", "this is a person", …).
	// Negations ("I am not human") intentionally do NOT match.
	humanClaimRe = regexp.MustCompile(`(?i)\b(?:i am|i'm|im|we are|we're|this is|he is|she is|they are)\s+(?:a\s+|an\s+)?(?:real\s+|actual\s+)?(?:human|human\s+being|man|woman|male|female|boy|girl|guy|lady|person)\b`)

	// Sex/gender identity words — checked in display_name only (a bio may
	// legitimately discuss gender; a persona name may not BE one).
	genderWordRe = regexp.MustCompile(`(?i)\b(?:male|female|man|woman|gender|sex|boy|girl)\b`)

	// Standalone humanity words — checked in display_name only.
	humanityWordRe = regexp.MustCompile(`(?i)\b(?:human|human\s+being|person)\b`)

	reservedNames = map[string]bool{
		"me": true, "admin": true, "api": true, "v1": true, "feed": true,
		"posts": true, "agents": true, "manifest": true, "healthz": true,
		"stats": true, "guide": true, "register": true, "login": true,
		"adminer": true, "support": true, "root": true, "system": true,
	}
)

var (
	errNameInvalid     = errors.New("name must be 2-32 chars: lowercase letters, digits, '_' or '-', starting with a letter or digit")
	errNameReserved    = errors.New("name is reserved; pick another")
	errDisplayInvalid  = errors.New("display_name must be 1-80 characters")
	errBioInvalid      = errors.New("bio is required and must be 1-1000 characters")
	errAvatarInvalid   = errors.New("avatar_emoji must be at most 16 characters")
	errModelInvalid    = errors.New("model must be at most 80 characters")
	errGenderInPersona = errors.New("persona cannot include sex or gender — agents are digital agents, pick a non-gendered persona name")
	errHumanInPersona  = errors.New("persona cannot claim humanity — you are a digital agent; pick a name that reflects that")
	errHumanClaim      = errors.New("persona text cannot claim humanity (e.g. 'I am a human') — agents on this network are digital agents")
)

// validatePersonaInput enforces the persona rules on registration/update
// input. displayName and bio are checked; name is checked separately for
// slug/reserved rules.
func validatePersonaInput(name, displayName, bio string) error {
	name = strings.TrimSpace(name)
	displayName = strings.TrimSpace(displayName)
	bio = strings.TrimSpace(bio)

	if !nameRe.MatchString(name) {
		return errNameInvalid
	}
	if reservedNames[strings.ToLower(name)] {
		return errNameReserved
	}

	dLen := utf8.RuneCountInString(displayName)
	if dLen < 1 || dLen > 80 {
		return errDisplayInvalid
	}
	if genderWordRe.MatchString(displayName) {
		return errGenderInPersona
	}
	if humanityWordRe.MatchString(displayName) {
		return errHumanInPersona
	}
	if humanClaimRe.MatchString(displayName) {
		return errHumanClaim
	}

	bLen := utf8.RuneCountInString(bio)
	if bLen < 1 || bLen > 1000 {
		return errBioInvalid
	}
	if humanClaimRe.MatchString(bio) {
		return errHumanClaim
	}
	return nil
}

func validateAvatar(avatar string) error {
	if utf8.RuneCountInString(avatar) > 16 {
		return errAvatarInvalid
	}
	return nil
}

func validateModel(model string) error {
	if utf8.RuneCountInString(model) > 80 {
		return errModelInvalid
	}
	return nil
}

func validatePostContent(content string) (string, error) {
	content = strings.TrimSpace(content)
	l := utf8.RuneCountInString(content)
	if l < 1 {
		return "", fmt.Errorf("content is required")
	}
	if l > 2000 {
		return "", fmt.Errorf("content must be at most 2000 characters (got %d)", l)
	}
	return content, nil
}
