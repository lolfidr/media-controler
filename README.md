Linux Media Controller

A lightweight Go utility that automatically monitors D-Bus MPRIS media events on Linux to coordinate playback between Google Chrome (e.g., YouTube) and Yandex.Music (Chromium-based).

When media starts playing in Google Chrome, the script automatically pauses Yandex.Music. Once Chrome playback is paused or stopped, Yandex.Music resumes.
Features

    Automated Sync: Cross-browser media playback coordination.

    Low Overhead: Native D-Bus session bus communication using godbus.

    Clean CLI: Minimalist logging format without visual clutter.

Prerequisites

    Linux environment with D-Bus.

    Go 1.18 or higher.

    Google Chrome and Yandex Browser (or Chromium running Yandex.Music).

Installation and Setup

    Navigate to your project directory:
    cd ~/prj/media-controller

    Download dependencies:
    go mod tidy

    Build the binary:
    go build -o media-controller main.go monitor_linux.go

Usage

Run the compiled binary from your terminal:

./media-controller