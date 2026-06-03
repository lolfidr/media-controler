//go:build linux

package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/godbus/dbus/v5"
)

var activePlayers = make(map[string]string)

func startMonitoring() {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		log.Fatalf("Failed to connect D-Bus: %v", err)
	}
	defer conn.Close()

	initPlayerMap(conn)

	ruleProps := "type='signal',interface='org.freedesktop.DBus.Properties',member='PropertiesChanged'"
	conn.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, ruleProps).Store()

	c := make(chan *dbus.Signal, 500)
	conn.Signal(c)

	for signal := range c {
		if signal.Name != "org.freedesktop.DBus.Properties.PropertiesChanged" {
			continue
		}

		if len(signal.Body) < 2 {
			continue
		}

		identity := getPlayerIdentity(conn, signal.Sender)
		if identity == "" {
			continue
		}

		changedProps, ok := signal.Body[1].(map[string]dbus.Variant)
		if !ok {
			continue
		}

		_, hasStatus := changedProps["PlaybackStatus"]
		_, hasMetadata := changedProps["Metadata"]

		if hasStatus || hasMetadata {
			idLower := strings.ToLower(identity)

			// Google Chrome handler
			if strings.Contains(idLower, "chrome") && !strings.Contains(idLower, "chromium") {
				status := getPlayerStatus(conn, signal.Sender)
				title := getPlayerTitle(conn, signal.Sender)

				fmt.Printf("[CHROME] Status: %s | Title: '%s'\n", status, title)

				if status == "Playing" {
					fmt.Println("  -> Action: Pausing Yandex.Music...")
					sendActionToTarget(conn, "yandex", "Pause")
				} else if status == "Paused" || status == "Stopped" {
					fmt.Println("  -> Action: Resuming Yandex.Music...")
					sendActionToTarget(conn, "yandex", "Play")
				}
			}

			// Yandex.Music (Chromium) handler
			if strings.Contains(idLower, "chromium") || strings.Contains(idLower, "yandex") {
				status := getPlayerStatus(conn, signal.Sender)
				title := getPlayerTitle(conn, signal.Sender)
				fmt.Printf("[YANDEX] Status: %s | Track: '%s'\n", status, title)
			}
		}
	}
}

func getPlayerIdentity(conn *dbus.Conn, sender string) string {
	obj := conn.Object(sender, "/org/mpris/MediaPlayer2")
	variant, err := obj.GetProperty("org.mpris.MediaPlayer2.Identity")
	if err != nil {
		return activePlayers[sender]
	}
	return variant.Value().(string)
}

func initPlayerMap(conn *dbus.Conn) {
	var names []string
	conn.BusObject().Call("org.freedesktop.DBus.ListNames", 0).Store(&names)
	for _, name := range names {
		if strings.HasPrefix(name, "org.mpris.MediaPlayer2.") {
			var owner string
			err := conn.BusObject().Call("org.freedesktop.DBus.GetNameOwner", 0, name).Store(&owner)
			if err == nil {
				activePlayers[owner] = name
				fmt.Printf("  -> Found player: %s (ID: %s)\n", name, owner)
			}
		}
	}
}

func getPlayerTitle(conn *dbus.Conn, sender string) string {
	obj := conn.Object(sender, "/org/mpris/MediaPlayer2")
	variant, err := obj.GetProperty("org.mpris.MediaPlayer2.Player.Metadata")
	if err != nil {
		return "No metadata"
	}

	metadata, ok := variant.Value().(map[string]dbus.Variant)
	if !ok {
		return "Empty metadata"
	}

	if titleVariant, found := metadata["xesam:title"]; found {
		return titleVariant.Value().(string)
	}
	return "No title"
}

func getPlayerStatus(conn *dbus.Conn, sender string) string {
	obj := conn.Object(sender, "/org/mpris/MediaPlayer2")
	variant, err := obj.GetProperty("org.mpris.MediaPlayer2.Player.PlaybackStatus")
	if err != nil {
		return "Unknown"
	}
	return variant.Value().(string)
}

func sendActionToTarget(conn *dbus.Conn, targetType string, action string) {
	var names []string
	conn.BusObject().Call("org.freedesktop.DBus.ListNames", 0).Store(&names)

	for _, name := range names {
		if !strings.HasPrefix(name, "org.mpris.MediaPlayer2.") {
			continue
		}

		obj := conn.Object(name, "/org/mpris/MediaPlayer2")
		variant, err := obj.GetProperty("org.mpris.MediaPlayer2.Identity")
		if err != nil {
			continue
		}

		idLower := strings.ToLower(variant.Value().(string))

		if targetType == "yandex" {
			if (strings.Contains(idLower, "chromium") || strings.Contains(idLower, "yandex")) && !strings.Contains(idLower, "google chrome") {
				obj.Call("org.mpris.MediaPlayer2.Player."+action, 0)
				fmt.Printf("  -> DBUS_SEND: %s to %s (%s)\n", action, name, variant.Value().(string))
			}
		}
	}
}
