package cmd

import (
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/karurosux/go-on-rails/internal/deps"
	"github.com/karurosux/go-on-rails/internal/generator"
	"github.com/karurosux/go-on-rails/internal/project"
	"github.com/karurosux/go-on-rails/internal/run"
)

func init() {
	mobileCmd := &cobra.Command{
		Use:   "mobile",
		Short: "Run the Flutter app against the gor API (scaffold it with `gor g mobile`)",
	}

	var device, apiURL string
	devCmd := &cobra.Command{
		Use:   "dev",
		Short: "Run the Flutter app pointed at the gor API",
		Long: "Run `flutter run` in mobile/ with API_URL set for the target device:\n" +
			"localhost for the iOS simulator, 10.0.2.2 for the Android emulator, and\n" +
			"this machine's LAN IP for a physical phone (same Wi-Fi as this machine).\n\n" +
			"Start the API first in another terminal: gor dev",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := project.Root()
			if err != nil {
				return err
			}
			if !generator.HasMobile(root) {
				return fmt.Errorf("no mobile app yet — scaffold one with `gor g mobile`")
			}
			if err := deps.Check("flutter"); err != nil {
				return err
			}
			port := project.Port(root)

			url := apiURL
			if url == "" {
				var note string
				url, note = apiURLFor(device, port)
				if note != "" {
					fmt.Println(note)
				}
			}
			fmt.Printf("Running the app with API_URL=%s (override with --api-url)\n", url)

			flutterArgs := []string{"run", "--dart-define=API_URL=" + url}
			if device != "" {
				flutterArgs = append(flutterArgs, "-d", device)
			}
			return run.Command(filepath.Join(root, "mobile"), "flutter", flutterArgs...)
		},
	}
	devCmd.Flags().StringVarP(&device, "device", "d", "", "flutter device id (see `flutter devices`)")
	devCmd.Flags().StringVar(&apiURL, "api-url", "", "override the API URL baked into the app")

	mobileCmd.AddCommand(devCmd)
	rootCmd.AddCommand(mobileCmd)
}

// flutterDevice is the part of `flutter devices --machine` output we read.
type flutterDevice struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	TargetPlatform string `json:"targetPlatform"`
	Emulator       bool   `json:"emulator"`
}

// apiURLFor picks the API URL the target device can reach: the Android
// emulator sees the host at 10.0.2.2, simulators at localhost, and a
// physical phone needs this machine's LAN IP. Detection failures fall back
// to localhost — --api-url always wins.
func apiURLFor(deviceID, port string) (url, note string) {
	localhost := "http://localhost:" + port

	out, err := exec.Command("flutter", "devices", "--machine").Output()
	if err != nil {
		return localhost, ""
	}
	// Older flutter versions print status lines before the JSON array.
	if i := strings.Index(string(out), "["); i >= 0 {
		out = out[i:]
	}
	var devices []flutterDevice
	if err := json.Unmarshal(out, &devices); err != nil {
		return localhost, ""
	}

	var target *flutterDevice
	for i, d := range devices {
		if deviceID != "" {
			if d.ID == deviceID || strings.HasPrefix(d.ID, deviceID) {
				target = &devices[i]
				break
			}
			continue
		}
		// No -d given: flutter will prefer a mobile device; mirror that by
		// picking the first iOS/Android entry.
		if strings.HasPrefix(d.TargetPlatform, "android") || strings.HasPrefix(d.TargetPlatform, "ios") {
			target = &devices[i]
			break
		}
	}
	if target == nil {
		return localhost, ""
	}

	android := strings.HasPrefix(target.TargetPlatform, "android")
	switch {
	case android && target.Emulator:
		return "http://10.0.2.2:" + port, ""
	case !android && target.Emulator: // iOS simulator shares the host network
		return localhost, ""
	case android || strings.HasPrefix(target.TargetPlatform, "ios"):
		if ip := lanIP(); ip != "" {
			return "http://" + ip + ":" + port,
				fmt.Sprintf("Physical device %q: the phone must reach this machine at %s (same Wi-Fi).", target.Name, ip)
		}
		return localhost,
			fmt.Sprintf("Physical device %q: could not detect a LAN IP — pass --api-url http://<this machine>:%s", target.Name, port)
	default:
		return localhost, ""
	}
}

// lanIP returns this machine's outbound LAN address ("" when offline).
func lanIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return ""
	}
	return addr.IP.String()
}
