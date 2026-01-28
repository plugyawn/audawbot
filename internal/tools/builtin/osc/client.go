// Package osc provides OSC (Open Sound Control) client for Sonic Pi
package osc

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Client is an OSC client for communicating with Sonic Pi
type Client struct {
	host  string
	port  int
	token string
	conn  net.Conn
}

// Config holds OSC client configuration
type Config struct {
	Host  string
	Port  int
	Token string
}

// SonicPiPorts holds the dynamic port configuration from Sonic Pi 4.x
type SonicPiPorts struct {
	Daemon int    // Port to send to daemon
	GUI    int    // Port GUI listens on
	Spider int    // Port to send code to Spider
	Tau    int    // Port for Tau
	Scsynth int   // Port for SuperCollider
	Token  string // Auth token
}

// DefaultConfig returns the default Sonic Pi OSC configuration
func DefaultConfig() Config {
	// Try to read dynamic config from Sonic Pi 4.x
	ports := ReadSonicPiPorts()
	if ports != nil && ports.Spider > 0 {
		return Config{
			Host:  "127.0.0.1",
			Port:  ports.Spider, // Use Spider port for code execution
			Token: ports.Token,
		}
	}

	// Fallback to default (Sonic Pi 3.x)
	return Config{
		Host:  "127.0.0.1",
		Port:  4560,
		Token: "MOGDAW",
	}
}

// ReadSonicPiPorts reads the dynamic port configuration from Sonic Pi 4.x gui.log
func ReadSonicPiPorts() *SonicPiPorts {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	guiLogPath := filepath.Join(home, ".sonic-pi", "log", "gui.log")
	file, err := os.Open(guiLogPath)
	if err != nil {
		return nil
	}
	defer file.Close()

	var ports SonicPiPorts
	var daemonOutputs []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// Parse daemon_stdout lines which contain the port info
		// Format: [API] [INFO ] : daemon_stdout: <value>
		if strings.Contains(line, "daemon_stdout:") {
			parts := strings.Split(line, "daemon_stdout:")
			if len(parts) >= 2 {
				val := strings.TrimSpace(parts[1])
				daemonOutputs = append(daemonOutputs, val)
			}
		}

		// Parse the OSC sender setup lines to understand port mapping
		if strings.Contains(line, "Setting up OSC sender to Spider on port") {
			parts := strings.Fields(line)
			if len(parts) > 0 {
				portStr := parts[len(parts)-1]
				if p, err := strconv.Atoi(portStr); err == nil {
					ports.Spider = p
				}
			}
		}
		if strings.Contains(line, "Setting up OSC sender to Daemon on port") {
			parts := strings.Fields(line)
			if len(parts) > 0 {
				portStr := parts[len(parts)-1]
				if p, err := strconv.Atoi(portStr); err == nil {
					ports.Daemon = p
				}
			}
		}
	}

	// The daemon outputs are in order:
	// 1. daemon port (33283)
	// 2. gui port (33278)
	// 3. spider port (33277)
	// 4. ? (33279)
	// 5. scsynth port (4560)
	// 6. ? (33280)
	// 7. ? (33282)
	// 8. token (-301390880)
	if len(daemonOutputs) >= 8 {
		// The last one is the token
		ports.Token = daemonOutputs[len(daemonOutputs)-1]

		// If we didn't get Spider port from the log line, use the 3rd daemon output
		if ports.Spider == 0 {
			if p, err := strconv.Atoi(daemonOutputs[2]); err == nil {
				ports.Spider = p
			}
		}
	}

	return &ports
}

// NewClient creates a new OSC client
func NewClient(cfg Config) *Client {
	token := cfg.Token
	if token == "" {
		token = "MOGDAW" // Fallback for older Sonic Pi versions
	}
	return &Client{
		host:  cfg.Host,
		port:  cfg.Port,
		token: token,
	}
}

// Connect establishes connection to Sonic Pi
func (c *Client) Connect() error {
	addr := fmt.Sprintf("%s:%d", c.host, c.port)
	conn, err := net.DialTimeout("udp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to Sonic Pi at %s: %w", addr, err)
	}
	c.conn = conn
	return nil
}

// Close closes the connection
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// RunCode sends code to Sonic Pi for execution
func (c *Client) RunCode(code string) error {
	if c.conn == nil {
		if err := c.Connect(); err != nil {
			return err
		}
	}

	// Build OSC message for /run-code
	// Sonic Pi 4.x format: /run-code ,is <token_int> <code_string>
	// The token must be sent as an int32, not a string
	msg := buildOSCRunCode("/run-code", c.token, code)

	_, err := c.conn.Write(msg)
	if err != nil {
		return fmt.Errorf("failed to send code to Sonic Pi: %w", err)
	}

	return nil
}

// StopAllJobs sends stop command to Sonic Pi
func (c *Client) StopAllJobs() error {
	if c.conn == nil {
		if err := c.Connect(); err != nil {
			return err
		}
	}

	// Build OSC message for /stop-all-jobs with int token
	msg := buildOSCWithIntToken("/stop-all-jobs", c.token)

	_, err := c.conn.Write(msg)
	if err != nil {
		return fmt.Errorf("failed to send stop command: %w", err)
	}

	return nil
}

// GetConfig returns the current client configuration for debugging
func (c *Client) GetConfig() (host string, port int, token string) {
	return c.host, c.port, c.token
}

// IsConnected checks if Sonic Pi is reachable
func (c *Client) IsConnected() bool {
	if c.conn == nil {
		if err := c.Connect(); err != nil {
			return false
		}
	}
	return true
}

// buildOSCMessage builds an OSC message with the given address and string arguments
func buildOSCMessage(address string, args ...string) []byte {
	var msg []byte

	// Add address (null-terminated, padded to 4 bytes)
	msg = append(msg, padString(address)...)

	// Add type tag string
	typeTag := ","
	for range args {
		typeTag += "s"
	}
	msg = append(msg, padString(typeTag)...)

	// Add arguments
	for _, arg := range args {
		msg = append(msg, padString(arg)...)
	}

	return msg
}

// buildOSCRunCode builds an OSC message for /run-code with int token and string code
// Sonic Pi 4.x requires: /run-code ,is <token_int32> <code_string>
func buildOSCRunCode(address string, token string, code string) []byte {
	var msg []byte

	// Add address
	msg = append(msg, padString(address)...)

	// Add type tag: integer, string
	msg = append(msg, padString(",is")...)

	// Add token as int32 big-endian
	tokenInt := parseToken(token)
	msg = append(msg, int32ToBytes(tokenInt)...)

	// Add code string
	msg = append(msg, padString(code)...)

	return msg
}

// buildOSCWithIntToken builds an OSC message with just an int token argument
func buildOSCWithIntToken(address string, token string) []byte {
	var msg []byte

	// Add address
	msg = append(msg, padString(address)...)

	// Add type tag: integer
	msg = append(msg, padString(",i")...)

	// Add token as int32 big-endian
	tokenInt := parseToken(token)
	msg = append(msg, int32ToBytes(tokenInt)...)

	return msg
}

// parseToken converts token string to int32
func parseToken(token string) int32 {
	// Parse as int64 first to handle negative numbers
	val, err := strconv.ParseInt(token, 10, 64)
	if err != nil {
		return 0
	}
	return int32(val)
}

// int32ToBytes converts int32 to big-endian bytes
func int32ToBytes(val int32) []byte {
	bytes := make([]byte, 4)
	binary.BigEndian.PutUint32(bytes, uint32(val))
	return bytes
}

// padString pads a string to a multiple of 4 bytes with null terminators
func padString(s string) []byte {
	// Add null terminator
	b := append([]byte(s), 0)

	// Pad to multiple of 4
	for len(b)%4 != 0 {
		b = append(b, 0)
	}

	return b
}

// buildOSCBundle builds an OSC bundle (for timed messages)
func buildOSCBundle(timetag uint64, messages ...[]byte) []byte {
	var bundle []byte

	// Bundle header
	bundle = append(bundle, padString("#bundle")...)

	// Timetag (NTP format - 8 bytes)
	tt := make([]byte, 8)
	binary.BigEndian.PutUint64(tt, timetag)
	bundle = append(bundle, tt...)

	// Add each message with its size
	for _, msg := range messages {
		size := make([]byte, 4)
		binary.BigEndian.PutUint32(size, uint32(len(msg)))
		bundle = append(bundle, size...)
		bundle = append(bundle, msg...)
	}

	return bundle
}
