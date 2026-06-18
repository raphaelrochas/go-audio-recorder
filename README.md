# Go audio recorder

Go utility that lists available audio source via PulseAudio and records the stream.

### Dependencies

This Project uses **PulseAudio**. Make sure the libraries are installed on your Linux system.

 **Debian:**
```bash
    sudo apt update
    sudo apt install libpulse-dev build-essential
```
 **Fedora:**
```bash
    sudo dnf install pulseaudio-libs-devel
```
**Arch:**
```bash
    sudo pacman -S libpulse
```
### 2. Go Dependencies
 
```bash
    go mod tidy
```
### Usage
```bash
    go run cmd/recorder/main.go
```
The output audio file will be saved as a .wav at the root of the project.

