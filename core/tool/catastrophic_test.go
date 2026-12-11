package tool

import "testing"

func TestCatastrophicPositive(t *testing.T) {
	cases := []string{
		"rm -rf /",
		"rm -fr /",
		"rm -r -f /",
		"rm --recursive --force /",
		"rm -rf $HOME",
		"rm -rf ~/",
		"rm -rf \"$HOME\"",
		"rm -rf $X", // dynamic target: fail closed
		"sudo rm -rf /",
		"bash -c 'rm -rf /'",
		"mkfs.ext4 /dev/sda1",
		"dd if=/dev/zero of=/dev/sda bs=1M",
		"shutdown -h now",
		"reboot",
		"poweroff",
		"git push --force origin main",
		"git push -f origin master",
		"git push --force-with-lease origin main",
		"git -C /repo push --force origin refs/heads/main",
	}
	for _, c := range cases {
		if !IsCatastrophicCommand(c) {
			t.Errorf("IsCatastrophicCommand(%q) = false, want true", c)
		}
	}
}

func TestCatastrophicNegative(t *testing.T) {
	cases := []string{
		"rm -rf ./build",
		"rm -rf /tmp/owltide-smoke",
		"rm -f notes.txt",
		"rm -r dir",
		"dd if=/dev/zero of=./disk.img bs=1M count=1",
		"git push origin main",
		"git push --force origin feature",
		"git status",
		"ls -la",
		"echo hello",
		"go test ./...",
		"cat /dev/null",
	}
	for _, c := range cases {
		if IsCatastrophicCommand(c) {
			t.Errorf("IsCatastrophicCommand(%q) = true, want false", c)
		}
	}
}

func TestCatastrophicDynamicFailClosed(t *testing.T) {
	// The dangerous position is dynamic: treat as catastrophic.
	if !IsCatastrophicCommand("rm -rf $(cat targets.txt)") {
		t.Fatal("dynamic rm target must be catastrophic")
	}
	if !IsCatastrophicCommand("dd of=$DEVICE if=/dev/zero") {
		t.Fatal("dynamic dd target must be catastrophic")
	}
}
