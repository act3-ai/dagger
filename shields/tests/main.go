// A test module for the shields parent module.

package main

import (
	"context"
	shields "dagger/tests/internal/dagger/clients/shields"
	"fmt"
	"strings"
)

type Tests struct{}

// +check
// Run Coverage, expect no errors, validate label, value, and color.
//
//nolint:dupl
func (t *Tests) Coverage(ctx context.Context) error {
	var tests = []struct {
		value float64
		color string
	}{
		// from inspecting svgs: https://github.com/badges/shields/blob/master/badge-maker/lib/color.js#L4
		{90.86, "#4b0"},     // brightgreen
		{82.0, "#67ac09"},   // green
		{75.025, "#d8b800"}, // yellow
		{55.45, "#ea7233"},  // orange
		{10.091, "#dd4343"}, // red
	}

	for _, t := range tests {
		svgRaw, err := shields.New().Coverage(t.value).Contents(ctx)
		if err != nil {
			return fmt.Errorf("getting svg contents: %w", err)
		}

		// check label
		if !strings.Contains(svgRaw, ">coverage<") {
			return fmt.Errorf("expected label 'coverage' not found in svg: %s", svgRaw)
		}

		// check truncated percentage value
		expectedValue := fmt.Sprintf("%.1f", t.value)
		if !strings.Contains(svgRaw, ">"+expectedValue+"<") {
			return fmt.Errorf("expected value %q not found in svg: %s", expectedValue, svgRaw)
		}

		// check color
		if !strings.Contains(svgRaw, t.color) {
			return fmt.Errorf("expected color %q for value %f not found in svg: %s", t.color, t.value, svgRaw)
		}
	}
	return nil
}

// +check
// Run Pylint, expect no errors, validate label, value, and color.
//
//nolint:dupl
func (t *Tests) Pylint(ctx context.Context) error {
	var tests = []struct {
		value float64
		color string
	}{
		// from inspecting svgs: https://github.com/badges/shields/blob/master/badge-maker/lib/color.js#L4
		{9.94, "#4b0"},     // brightgreen
		{8.77, "#67ac09"},  // green
		{7.145, "#d8b800"}, // yellow
		{5.99, "#ea7233"},  // orange
		{3.2, "#dd4343"},   // red
	}

	for _, t := range tests {
		svgRaw, err := shields.New().Pylint(t.value).Contents(ctx)
		if err != nil {
			return fmt.Errorf("getting svg contents: %w", err)
		}

		// check label
		if !strings.Contains(svgRaw, ">pylint<") {
			return fmt.Errorf("expected label 'coverage' not found in svg: %s", svgRaw)
		}

		// check truncated percentage value
		expectedValue := fmt.Sprintf("%.1f", t.value)
		if !strings.Contains(svgRaw, ">"+expectedValue+"<") {
			return fmt.Errorf("expected value %q not found in svg: %s", expectedValue, svgRaw)
		}

		// check color
		if !strings.Contains(svgRaw, t.color) {
			return fmt.Errorf("expected color %q for value %f not found in svg: %s", t.color, t.value, svgRaw)
		}
	}
	return nil
}

// +check
// Run PipelineStatus, expect no errors, validate label, value, and color.
func (t *Tests) PipelineStatus(ctx context.Context) error {
	var tests = []struct {
		passing bool
		color   string
	}{
		// from inspecting svgs: https://github.com/badges/shields/blob/master/badge-maker/lib/color.js#L4
		{true, "#4b0"},     // brightgreen
		{false, "#dd4343"}, // red
	}

	for _, t := range tests {
		svgRaw, err := shields.New().PipelineStatus(t.passing).Contents(ctx)
		if err != nil {
			return fmt.Errorf("getting svg contents: %w", err)
		}

		// check label
		if !strings.Contains(svgRaw, ">pipeline<") {
			return fmt.Errorf("expected label 'coverage' not found in svg: %s", svgRaw)
		}

		// check value
		expectedValue := "failing"
		if t.passing {
			expectedValue = "passing"
		}
		if !strings.Contains(svgRaw, ">"+expectedValue+"<") {
			return fmt.Errorf("expected value %q not found in svg: %s", expectedValue, svgRaw)
		}

		// check color
		if !strings.Contains(svgRaw, t.color) {
			return fmt.Errorf("expected color %q for value %s not found in svg: %s", t.color, expectedValue, svgRaw)
		}
	}
	return nil
}

// +check
// Run Version, expect no errors, validate label, value, and color.
func (t *Tests) Version(ctx context.Context) error {
	const (
		defaultLabel = "version"
		defaultColor = "#007ec6" // blue
	)
	var tests = []struct {
		label   string
		version string
		color   string
	}{
		// from inspecting svgs: https://github.com/badges/shields/tree/master/badge-maker#colors
		{"", "v1.2.3", ""},        // default label ("version"), default color (blue)
		{"foo", "v1.2.3", ""},     // custom label, default color (blue)
		{"", "v1.2.3", "#4b0"},    // default label ("version"), custom color (brightgreen)
		{"bar", "v1.2.3", "#4b0"}, // custom label, custom color (brightgreen)
	}

	for _, t := range tests {
		opts := shields.ShieldsVersionOpts{
			Label: t.label,
			Color: strings.TrimPrefix(t.color, "#"),
		}
		svgRaw, err := shields.New().Version(t.version, opts).Contents(ctx)
		if err != nil {
			return fmt.Errorf("getting svg contents: %w", err)
		}

		// check label
		expectedLabel := t.label
		if t.label == "" {
			expectedLabel = defaultLabel
		}
		if !strings.Contains(svgRaw, fmt.Sprintf(">%s<", expectedLabel)) {
			return fmt.Errorf("expected label %q not found in svg: %s", expectedLabel, svgRaw)
		}

		// check value
		if !strings.Contains(svgRaw, fmt.Sprintf(">%s<", t.version)) {
			return fmt.Errorf("expected value %q not found in svg: %s", t.version, svgRaw)
		}

		// check color
		expectedColor := t.color
		if t.color == "" {
			expectedColor = defaultColor
		}
		if !strings.Contains(svgRaw, expectedColor) {
			return fmt.Errorf("expected color %q not found in svg: %s", expectedColor, svgRaw)
		}
	}
	return nil
}

// +check
// Run License, expect no errors, validate label, value, and color.
func (t *Tests) License(ctx context.Context) error {
	const (
		defaultColor = "#b8860b" // dark gold
	)
	var tests = []struct {
		name  string
		color string
	}{
		// from inspecting svgs: https://github.com/badges/shields/tree/master/badge-maker#colors
		{"MIT", ""},     // default color (dark gold)
		{"foo", "#4b0"}, // custom color
	}

	for _, t := range tests {
		opts := shields.ShieldsLicenseOpts{
			Color: strings.TrimPrefix(t.color, "#"),
		}
		svgRaw, err := shields.New().License(t.name, opts).Contents(ctx)
		if err != nil {
			return fmt.Errorf("getting svg contents: %w", err)
		}

		// check label
		if !strings.Contains(svgRaw, ">license<") {
			return fmt.Errorf("expected label 'license' not found in svg: %s", svgRaw)
		}

		// check value
		if !strings.Contains(svgRaw, fmt.Sprintf(">%s<", t.name)) {
			return fmt.Errorf("expected value %q not found in svg: %s", t.name, svgRaw)
		}

		// check color
		expectedColor := t.color
		if t.color == "" {
			expectedColor = defaultColor
		}
		if !strings.Contains(svgRaw, expectedColor) {
			return fmt.Errorf("expected color %q not found in svg: %s", expectedColor, svgRaw)
		}
	}
	return nil
}

func (t *Tests) SendQuery(ctx context.Context) error {
	// test if we can query the public remote
	label := "foo"
	value := "bar"
	opts := shields.ShieldsSendQueryOpts{
		Label:      label,
		RemoteHost: "https://img.shields.io",
	}

	svgRaw, err := shields.New().SendQuery(value, value, opts).Contents(ctx)
	if err != nil {
		return fmt.Errorf("getting svg contents from public remote: %w", err)
	}

	// check label
	if !strings.Contains(svgRaw, fmt.Sprintf(">%s<", label)) {
		return fmt.Errorf("expected label %q not found in svg: %s", label, svgRaw)
	}

	// check value
	if !strings.Contains(svgRaw, fmt.Sprintf(">%s<", value)) {
		return fmt.Errorf("expected value %q not found in svg: %s", value, svgRaw)
	}

	return nil
}
