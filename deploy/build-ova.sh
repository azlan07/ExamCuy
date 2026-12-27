#!/bin/sh
# Builds deploy/examify.ova, a ready-to-import VirtualBox appliance.
# Needs: VirtualBox, curl, ssh, python3, internet, and whatever build-bundle.sh needs.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
sh deploy/build-bundle.sh

work=$(mktemp -d)
vm=examify-build-$$
http_pid=
cleanup() {
	[ -z "$http_pid" ] || kill "$http_pid" 2>/dev/null || true
	VBoxManage controlvm "$vm" poweroff >/dev/null 2>&1 && sleep 5 || true
	VBoxManage unregistervm "$vm" --delete >/dev/null 2>&1 || true
	VBoxManage closemedium disk "$work/disk.vdi" >/dev/null 2>&1 || true
	rm -rf "$work"
}
trap cleanup EXIT
trap 'exit 1' INT TERM

# Downloads stay in their own directory, apart from anything that gets executed.
mkdir "$work/dl" "$work/seed"
image=debian-12-generic-amd64.tar.xz
url=https://cloud.debian.org/images/cloud/bookworm/latest
(cd "$work/dl" && curl -fsSLO "$url/SHA512SUMS" && curl -fSLO "$url/$image" && grep " $image\$" SHA512SUMS | sha512sum -c -)
tar -xf "$work/dl/$image" -C "$work/dl" disk.raw
VBoxManage convertfromraw "$work/dl/disk.raw" "$work/disk.vdi" --format VDI >/dev/null
VBoxManage modifymedium disk "$work/disk.vdi" --resize 20480 >/dev/null
rm "$work/dl/disk.raw"

ssh-keygen -q -t ed25519 -N '' -f "$work/key"
printf 'instance-id: examify-build\n' > "$work/seed/meta-data"
: > "$work/seed/vendor-data"
printf '#cloud-config\ndisable_root: false\nusers:\n  - name: root\n    ssh_authorized_keys:\n      - %s\n' "$(cat "$work/key.pub")" > "$work/seed/user-data"
python3 -I -m http.server 8123 --bind 127.0.0.1 --directory "$work/seed" >"$work/http.log" 2>&1 &
http_pid=$!

VBoxManage createvm --name "$vm" --ostype Debian_64 --basefolder "$work/vm" --register >/dev/null
VBoxManage modifyvm "$vm" --memory 2048 --cpus 2 --ioapic on --rtc-use-utc on --graphicscontroller vmsvga --audio-enabled off \
	--uart1 0x3F8 4 --uartmode1 file "$work/console.log" \
	--nic1 nat --nictype1 virtio --nat-pf1 ssh,tcp,127.0.0.1,2222,,22 --nat-localhostreachable1 on
VBoxManage setextradata "$vm" VBoxInternal/Devices/pcbios/0/Config/DmiSystemSerial 'ds=nocloud-net;s=http://10.0.2.2:8123/'
VBoxManage storagectl "$vm" --name sata --add sata --controller IntelAhci --portcount 1
VBoxManage storageattach "$vm" --storagectl sata --port 0 --device 0 --type hdd --medium "$work/disk.vdi" --discard on --nonrotational on
VBoxManage startvm "$vm" --type headless >/dev/null

opts="-i $work/key -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5 -o LogLevel=ERROR"
tries=0
# shellcheck disable=SC2086
until ssh $opts -p 2222 root@127.0.0.1 'cloud-init status --wait' >/dev/null 2>&1; do
	tries=$((tries + 1))
	[ "$tries" -lt 90 ] || {
		echo "build VM did not come up" >&2
		tail -40 "$work/console.log" "$work/http.log" >&2
		# shellcheck disable=SC2086
		ssh $opts -p 2222 root@127.0.0.1 'cloud-init status --long' >&2 || true
		exit 1
	}
	sleep 5
done
# shellcheck disable=SC2086
{
	scp $opts -P 2222 deploy/examify-bundle.tar.gz root@127.0.0.1:/tmp/bundle.tar.gz
	scp $opts -P 2222 -r deploy/appliance root@127.0.0.1:/tmp/appliance
	ssh $opts -p 2222 root@127.0.0.1 'sh /tmp/appliance/provision.sh'
}
until VBoxManage showvminfo "$vm" --machinereadable | grep -q 'VMState="poweroff"'; do sleep 3; done
sleep 3

bridge=$(VBoxManage list bridgedifs | awk '/^Name:/{print $2; exit}')
VBoxManage setextradata "$vm" VBoxInternal/Devices/pcbios/0/Config/DmiSystemSerial
VBoxManage modifyvm "$vm" --nat-pf1 delete ssh
VBoxManage modifyvm "$vm" --uart1 off
VBoxManage modifyvm "$vm" --nic1 bridged --bridgeadapter1 "$bridge"
rm -f "$root/deploy/examify.ova"
VBoxManage export "$vm" -o "$root/deploy/examify.ova" --vsys 0 --vmname cuyexam
(cd deploy && sha256sum examify.ova > examify.ova.sha256)
ls -lh deploy/examify.ova
