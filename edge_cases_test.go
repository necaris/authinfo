package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Test edge cases and error conditions
func TestNetrcParsingEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected []AuthEntry
	}{
		{
			name:     "malformed entries",
			content:  "machine machine login login password",
			expected: []AuthEntry{{Machine: "machine", Login: "login", Password: "", Port: "", Protocol: ""}},
		},
		{
			name:     "incomplete entries",
			content:  "machine incomplete.com login",
			expected: []AuthEntry{{Machine: "incomplete.com", Login: "", Password: "", Port: "", Protocol: ""}},
		},
		{
			name:     "only machine",
			content:  "machine only.com",
			expected: []AuthEntry{{Machine: "only.com", Login: "", Password: "", Port: "", Protocol: ""}},
		},
		{
			name:     "quoted password at end",
			content:  `machine test.com password "quoted password"`,
			expected: []AuthEntry{{Machine: "test.com", Login: "", Password: "quoted password", Port: "", Protocol: ""}},
		},
		{
			name:     "unclosed quote",
			content:  `machine test.com password "unclosed quote`,
			expected: []AuthEntry{{Machine: "test.com", Login: "", Password: "unclosed quote", Port: "", Protocol: ""}},
		},
		{
			name:     "empty quoted password",
			content:  `machine test.com password ""`,
			expected: []AuthEntry{{Machine: "test.com", Login: "", Password: "", Port: "", Protocol: ""}},
		},
		{
			name:     "multiple spaces",
			content:  "machine    test.com     login    user     password    pass",
			expected: []AuthEntry{{Machine: "test.com", Login: "user", Password: "pass", Port: "", Protocol: ""}},
		},
		{
			name:     "tabs and mixed whitespace",
			content:  "machine\ttest.com\t\tlogin\tuser\tpassword\tpass",
			expected: []AuthEntry{{Machine: "test.com", Login: "user", Password: "pass", Port: "", Protocol: ""}},
		},
		{
			name:     "default without values",
			content:  "default",
			expected: []AuthEntry{{Machine: "default", Login: "", Password: "", Port: "", Protocol: ""}},
		},
		{
			name:     "multiple defaults",
			content:  "default password pass1\ndefault login user2",
			expected: []AuthEntry{
				{Machine: "default", Login: "", Password: "pass1", Port: "", Protocol: ""},
				{Machine: "default", Login: "user2", Password: "", Port: "", Protocol: ""},
			},
		},
		{
			name: "complex quoted scenarios",
			content: `machine test1.com password "password with \"nested quotes\""
machine test2.com password "password with 'single quotes'"
machine test3.com password "multi word password"`,
			expected: []AuthEntry{
				{Machine: "test1.com", Login: "", Password: `password with \"nested quotes\"`, Port: "", Protocol: ""},
				{Machine: "test2.com", Login: "", Password: "password with 'single quotes'", Port: "", Protocol: ""},
				{Machine: "test3.com", Login: "", Password: "multi word password", Port: "", Protocol: ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseNetrc(tt.content)
			if len(result) != len(tt.expected) {
				t.Errorf("parseNetrc() returned %d entries, want %d", len(result), len(tt.expected))
				return
			}
			for i, entry := range result {
				expected := tt.expected[i]
				if entry != expected {
					t.Errorf("parseNetrc() entry %d = %+v, want %+v", i, entry, expected)
				}
			}
		})
	}
}

func TestFindMatchesEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		entries  []AuthEntry
		config   *Config
		expected []AuthEntry
	}{
		{
			name:     "empty entries",
			entries:  []AuthEntry{},
			config:   &Config{Hostname: "test.com"},
			expected: []AuthEntry{},
		},
		{
			name: "no default fallback",
			entries: []AuthEntry{
				{Machine: "other.com", Login: "user", Password: "pass"},
			},
			config:   &Config{Hostname: "test.com"},
			expected: []AuthEntry{},
		},
		{
			name: "user filter no match",
			entries: []AuthEntry{
				{Machine: "test.com", Login: "user1", Password: "pass1"},
				{Machine: "test.com", Login: "user2", Password: "pass2"},
			},
			config:   &Config{Hostname: "test.com", User: "user3"},
			expected: []AuthEntry{},
		},
		{
			name: "port filter no match",
			entries: []AuthEntry{
				{Machine: "test.com", Login: "user", Password: "pass", Port: "80"},
			},
			config:   &Config{Hostname: "test.com", Port: "443"},
			expected: []AuthEntry{},
		},
		{
			name: "exact match priority over default",
			entries: []AuthEntry{
				{Machine: "default", Login: "defaultuser", Password: "defaultpass"},
				{Machine: "test.com", Login: "user", Password: "pass"},
			},
			config:   &Config{Hostname: "test.com"},
			expected: []AuthEntry{{Machine: "test.com", Login: "user", Password: "pass"}},
		},
		{
			name: "case sensitive matching",
			entries: []AuthEntry{
				{Machine: "Test.Com", Login: "user", Password: "pass"},
			},
			config:   &Config{Hostname: "test.com"},
			expected: []AuthEntry{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findMatches(tt.entries, tt.config)
			if len(result) != len(tt.expected) {
				t.Errorf("findMatches() returned %d matches, want %d", len(result), len(tt.expected))
				return
			}
			for i, match := range result {
				if match != tt.expected[i] {
					t.Errorf("findMatches() match %d = %+v, want %+v", i, match, tt.expected[i])
				}
			}
		})
	}
}

func TestSpecialCharacterHandling(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		hostname string
		expected string
	}{
		{
			name:     "unicode characters",
			content:  "machine tëst.com login üser password pässwörd",
			hostname: "tëst.com",
			expected: "pässwörd",
		},
		{
			name:     "numeric hostnames",
			content:  "machine 192.168.1.1 login user password pass",
			hostname: "192.168.1.1",
			expected: "pass",
		},
		{
			name:     "hostname with hyphens",
			content:  "machine test-server.example-domain.com login user password pass",
			hostname: "test-server.example-domain.com",
			expected: "pass",
		},
		{
			name:     "hostname with underscores",
			content:  "machine test_server.com login user password pass",
			hostname: "test_server.com",
			expected: "pass",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := parseNetrc(tt.content)
			config := &Config{Hostname: tt.hostname, Field: "password"}
			matches := findMatches(entries, config)
			
			if len(matches) == 0 {
				t.Errorf("No matches found for hostname %q", tt.hostname)
				return
			}
			
			if matches[0].Password != tt.expected {
				t.Errorf("Expected password %q, got %q", tt.expected, matches[0].Password)
			}
		})
	}
}

func TestFileHandlingEdgeCases(t *testing.T) {
	tempDir := t.TempDir()

	tests := []struct {
		name        string
		setup       func() (string, error)
		expectError bool
		errorString string
	}{
		{
			name: "empty file",
			setup: func() (string, error) {
				path := filepath.Join(tempDir, "empty")
				return path, os.WriteFile(path, []byte(""), 0600)
			},
			expectError: false,
		},
		{
			name: "file with only comments",
			setup: func() (string, error) {
				path := filepath.Join(tempDir, "comments-only")
				content := "# Only comments\n# Nothing else"
				return path, os.WriteFile(path, []byte(content), 0600)
			},
			expectError: false,
		},
		{
			name: "file with only whitespace",
			setup: func() (string, error) {
				path := filepath.Join(tempDir, "whitespace-only")
				content := "   \n\t\n   \n"
				return path, os.WriteFile(path, []byte(content), 0600)
			},
			expectError: false,
		},
		{
			name: "binary file",
			setup: func() (string, error) {
				path := filepath.Join(tempDir, "binary")
				content := []byte{0x00, 0x01, 0x02, 0xFF, 0xFE}
				return path, os.WriteFile(path, content, 0600)
			},
			expectError: false, // Should handle gracefully
		},
		{
			name: "directory instead of file",
			setup: func() (string, error) {
				path := filepath.Join(tempDir, "directory")
				return path, os.Mkdir(path, 0755)
			},
			expectError: true,
			errorString: "is a directory",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, setupErr := tt.setup()
			if setupErr != nil {
				t.Fatalf("Setup failed: %v", setupErr)
			}

			_, err := readAuthFile(path)
			
			if tt.expectError && err == nil {
				t.Errorf("Expected error but got none")
			} else if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			} else if tt.expectError && err != nil && tt.errorString != "" {
				if !strings.Contains(err.Error(), tt.errorString) {
					t.Errorf("Expected error to contain %q, got %q", tt.errorString, err.Error())
				}
			}
		})
	}
}

func TestOutputFormattingEdgeCases(t *testing.T) {

	// Test export format with special characters
	t.Run("export format escaping", func(t *testing.T) {
		// Capture output by redirecting to a buffer would be complex here
		// So we test the escaping functions directly which are used by printExports
		
		specialEntry := AuthEntry{
			Machine:  "test.com",
			Login:    "user with spaces",
			Password: "password with $variables and 'quotes'",
			Port:     "443",
		}
		
		escapedUser := shellEscape(specialEntry.Login)
		escapedPassword := shellEscape(specialEntry.Password)
		
		if !strings.Contains(escapedUser, "'user with spaces'") {
			t.Errorf("User not properly escaped: %s", escapedUser)
		}
		
		if !strings.Contains(escapedPassword, "'password with $variables and") {
			t.Errorf("Password not properly escaped: %s", escapedPassword)
		}
	})
}

func TestConfigurationEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		hostname string
		prefix   string
		expected string
	}{
		{
			name:     "hostname with dots and hyphens",
			hostname: "test-server.example-domain.co.uk",
			prefix:   "",
			expected: "TEST_SERVER_EXAMPLE_DOMAIN_CO_UK",
		},
		{
			name:     "hostname with numbers",
			hostname: "server1.zone2.example3.com",
			prefix:   "",
			expected: "SERVER1_ZONE2_EXAMPLE3_COM",
		},
		{
			name:     "IP address",
			hostname: "192.168.1.100",
			prefix:   "",
			expected: "192_168_1_100",
		},
		{
			name:     "localhost",
			hostname: "localhost",
			prefix:   "",
			expected: "LOCALHOST",
		},
		{
			name:     "custom prefix overrides",
			hostname: "any.hostname.com",
			prefix:   "CUSTOM_PREFIX",
			expected: "CUSTOM_PREFIX",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generatePrefix(tt.hostname, tt.prefix)
			if result != tt.expected {
				t.Errorf("generatePrefix(%q, %q) = %q, want %q", 
					tt.hostname, tt.prefix, result, tt.expected)
			}
		})
	}
}

func TestLargeFileHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping large file test in short mode")
	}

	tempDir := t.TempDir()
	largeFile := filepath.Join(tempDir, "large-authinfo")
	
	// Create a large file with many entries
	file, err := os.Create(largeFile)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	// Write 10000 entries
	for i := 0; i < 10000; i++ {
		line := fmt.Sprintf("machine host%d.com login user%d password pass%d\n", i, i, i)
		_, err := file.WriteString(line)
		if err != nil {
			t.Fatal(err)
		}
	}
	file.Close()

	// Test that we can parse and find entries in the large file
	entries, err := readAuthFile(largeFile)
	if err != nil {
		t.Errorf("Failed to read large file: %v", err)
		return
	}

	if len(entries) != 10000 {
		t.Errorf("Expected 10000 entries, got %d", len(entries))
	}

	// Test finding a specific entry
	config := &Config{Hostname: "host5000.com"}
	matches := findMatches(entries, config)
	
	if len(matches) != 1 {
		t.Errorf("Expected 1 match, got %d", len(matches))
		return
	}

	if matches[0].Login != "user5000" || matches[0].Password != "pass5000" {
		t.Errorf("Wrong match found: %+v", matches[0])
	}
}