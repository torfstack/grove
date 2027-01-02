package tray

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

type launchdJob struct {
	PID       int32
	Target    string
	Label     string
	State     string
	Path      string
	Program   string
	Arguments []string
}

func parseLaunchctlJob(output []byte, label string) (launchdJob, error) {
	if len(output) == 0 || len(output) > 1024*1024 || !utf8.Valid(output) || strings.ContainsRune(string(output), '\x00') {
		return launchdJob{}, fmt.Errorf("invalid launchctl output")
	}
	lines := strings.Split(string(output), "\n")
	header := strings.TrimSpace(strings.TrimSuffix(lines[0], "\r"))
	if !strings.HasSuffix(header, " = {") {
		return launchdJob{}, fmt.Errorf("unknown launchctl header")
	}
	target := strings.TrimSuffix(header, " = {")
	parts := strings.Split(target, "/")
	if len(parts) != 3 || parts[0] != "gui" || parts[2] != label {
		return launchdJob{}, fmt.Errorf("launchctl target mismatch")
	}
	if _, err := strconv.ParseUint(parts[1], 10, 32); err != nil {
		return launchdJob{}, fmt.Errorf("invalid launchctl domain")
	}

	job := launchdJob{Target: target, Label: label}
	if err := job.parseBody(lines[1:]); err != nil {
		return launchdJob{}, err
	}
	return job, nil
}

func (job *launchdJob) parseBody(lines []string) error {
	depth := 1
	for len(lines) > 0 {
		line := strings.TrimSpace(strings.TrimSuffix(lines[0], "\r"))
		lines = lines[1:]
		if depth == 0 {
			if line != "" {
				return fmt.Errorf("unexpected launchctl trailing data")
			}
			continue
		}
		if line == "}" {
			depth--
			continue
		}
		if strings.HasSuffix(line, " = {") && (depth != 1 || line != "arguments = {") {
			depth++
			continue
		}
		if depth != 1 {
			continue
		}
		if line == "arguments = {" {
			if job.Arguments != nil {
				return fmt.Errorf("duplicate launchctl arguments")
			}
			var err error
			job.Arguments, lines, err = parseLaunchArguments(lines)
			if err != nil {
				return err
			}
		} else if err := job.parseField(line); err != nil {
			return err
		}
	}
	if depth != 0 || job.State == "" || job.Path == "" || job.Program == "" || len(job.Arguments) == 0 || job.Arguments[0] != job.Program {
		return fmt.Errorf("incomplete launchctl job")
	}
	return nil
}

func (job *launchdJob) parseField(line string) error {
	if raw, ok := strings.CutPrefix(line, "pid = "); ok {
		pid, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || pid <= 0 || job.PID != 0 {
			return fmt.Errorf("invalid launchctl pid")
		}
		job.PID = int32(pid)
		return nil
	}
	if strings.HasPrefix(line, "state = ") {
		if job.State != "" {
			return fmt.Errorf("duplicate launchctl state")
		}
		job.State = strings.TrimPrefix(line, "state = ")
		switch job.State {
		case "running", "not running", "waiting", "exited", "spawn scheduled", "throttled", "uninitialized":
		default:
			return fmt.Errorf("unknown launchctl state")
		}

		return nil
	}
	if strings.HasPrefix(line, "program = ") {
		if job.Program != "" {
			return fmt.Errorf("duplicate launchctl program")
		}
		job.Program = strings.TrimPrefix(line, "program = ")
		if job.Program == "" {
			return fmt.Errorf("empty launchctl program")
		}

		return nil
	}
	if strings.HasPrefix(line, "path = ") {
		if job.Path != "" {
			return fmt.Errorf("duplicate launchctl path")
		}
		job.Path = strings.TrimPrefix(line, "path = ")
		if job.Path == "" {
			return fmt.Errorf("empty launchctl path")
		}

		return nil
	}
	return nil
}

func parseLaunchArguments(lines []string) ([]string, []string, error) {
	args := []string{}
	for i, line := range lines {
		raw := strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(raw) == "}" {
			return args, lines[i+1:], nil
		}
		arg := strings.TrimLeft(raw, "\t ")
		if arg == "" || strings.TrimSpace(arg) != arg {
			return nil, nil, fmt.Errorf("invalid launchctl argument")
		}
		args = append(args, arg)
	}
	return nil, nil, fmt.Errorf("unterminated launchctl arguments")
}

func launchdServiceNotFound(output []byte, label string, uid uint32) bool {
	if len(output) == 0 || len(output) > 4096 || !utf8.Valid(output) {
		return false
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) != 2 || strings.TrimSpace(lines[0]) != "Bad request." {
		return false
	}
	want := fmt.Sprintf("Could not find service %q in domain for user gui: %d", label, uid)
	return strings.TrimSpace(lines[1]) == want
}
