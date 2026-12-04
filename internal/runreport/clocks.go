package runreport

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// ParseClocks reads a clocks.txt: one line per machine, its name and how many milliseconds its
// clock is ahead of the clock of the machine that ran the block (negative when behind). Lines
// starting with # are comments.
func ParseClocks(reader io.Reader) (map[string]time.Duration, error) {
	offsets := map[string]time.Duration{}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) != 2 {
			return offsets, fmt.Errorf("clocks line %q: want '<machine> <offset_ms>'", scanner.Text())
		}
		milliseconds, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			return offsets, fmt.Errorf("clocks line %q: %w", scanner.Text(), err)
		}
		offsets[fields[0]] = time.Duration(milliseconds * float64(time.Millisecond))
	}
	return offsets, scanner.Err()
}
