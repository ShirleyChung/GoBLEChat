package cli

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Message represents a chat message with metadata
type Message struct {
	Text      string
	Direction string // "SEND" or "RECV"
	Role      string // "PERIPHERAL" or "CENTRAL"
	Timestamp time.Time
}

// Console handles CLI input/output and signal handling
type Console struct {
	inputChan  chan string
	outputChan chan Message
	done       chan struct{}
}

// NewConsole creates a new console handler
func NewConsole() *Console {
	return &Console{
		inputChan:  make(chan string, 10),
		outputChan: make(chan Message, 100),
		done:       make(chan struct{}),
	}
}

// Start begins reading from stdin in a goroutine
func (c *Console) Start() {
	scanner := bufio.NewScanner(os.Stdin)
	go func() {
		defer close(c.inputChan)
		for {
			select {
			case <-c.done:
				return
			default:
				if scanner.Scan() {
					text := scanner.Text()
					if text != "" {
						select {
						case c.inputChan <- text:
						case <-c.done:
							return
						}
					}
				} else {
					// EOF or error
					return
				}
			}
		}
	}()
}

// ReadInput returns a channel to read user input
func (c *Console) ReadInput() <-chan string {
	return c.inputChan
}

// WriteMessage formats and prints a message to stdout
func (c *Console) WriteMessage(msg Message) {
	timestamp := msg.Timestamp.Format("2006-01-02T15:04:05Z07:00")
	fmt.Printf("[%s][%s][%s] %s\n", timestamp, msg.Role, msg.Direction, msg.Text)
}

// WriteOutput sends a message to the output channel
func (c *Console) WriteOutput(msg Message) {
	select {
	case c.outputChan <- msg:
	case <-c.done:
	}
}

// ReadOutput returns a channel to read output messages
func (c *Console) ReadOutput() <-chan Message {
	return c.outputChan
}

// HandleSignals sets up signal handling for graceful shutdown
func (c *Console) HandleSignals() <-chan os.Signal {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	return sigChan
}

// Stop stops the console handler
func (c *Console) Stop() {
	close(c.done)
}

// LogInfo prints an info message
func (c *Console) LogInfo(role, format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02T15:04:05Z07:00")
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("[%s][%s][INFO] %s\n", timestamp, role, msg)
}

// LogError prints an error message
func (c *Console) LogError(role, format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02T15:04:05Z07:00")
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("[%s][%s][ERROR] %s\n", timestamp, role, msg)
}
