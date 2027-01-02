#!/usr/bin/env python3
"""Create a Debian ARM64 UTM SE bundle with the native Hermes first-boot installer."""
import argparse,hashlib,json,os,plistlib,secrets,shutil,subprocess,uuid,zipfile
from pathlib import Path
from getpass import getpass

# Official Debian 13 genericcloud ARM64 image, verified 2027-01-02 against SHA512SUMS.
IMAGE_SHA512='de0b8fb0fecd1b157307c6be5cd1dc75422e16b3663be3ac8a36063c0d42c4bdb89977c4d2c5946baa679c3afa02cce6327117608ae794127b68f981494493f7'
BASE=Path(__file__).resolve().parent

def digest(path,algo):
    h=hashlib.new(algo)
    with path.open('rb') as f:
        for b in iter(lambda:f.read(1<<20),b''):h.update(b)
    return h.hexdigest()

def config(data):
    # ConfigurationVersion=4, as declared by UTMConfiguration.swift. No Hypervisor/JIT.
    return {'Backend':'QEMU','ConfigurationVersion':4,
      'Information':{'Name':'Hermes ARM64','IconCustom':False,'UUID':str(uuid.uuid4()),'Notes':'Debian ARM64 appliance for UTM SE. Native RNK and Hermes services; iOS left unchanged.'},
      'System':{'Architecture':'aarch64','Target':'virt','CPU':'default','CPUFlagsAdd':[],'CPUFlagsRemove':[],'CPUCount':2,'ForceMulticore':False,'MemorySize':1536,'JITCacheSize':0},
      'QEMU':{'DebugLog':False,'UEFIBoot':True,'RNGDevice':True,'BalloonDevice':False,'TPMDevice':False,'Hypervisor':False,'TSO':False,'RTCLocalTime':False,'PS2Controller':False,'MemoryLock':False,'AdditionalArguments':[]},
      'Input':{'UsbBusSupport':'2.0','UsbSharing':False,'MaximumUsbShare':0},
      'Sharing':{'DirectoryShareMode':'None','DirectoryShareReadOnly':True,'ClipboardSharing':False},
      'Display':[],'Sound':[],
      'Drive':[{'ImageName':'guest.qcow2','ImageType':'Disk','Interface':'VirtIO','InterfaceVersion':1,'Identifier':str(uuid.uuid4()),'ReadOnly':False},
               {'ImageName':'seed.iso','ImageType':'Disk','Interface':'VirtIO','InterfaceVersion':1,'Identifier':str(uuid.uuid4()),'ReadOnly':True}],
      'Network':[{'Mode':'Emulated','Hardware':'virtio-net-pci','MacAddress':'02:'+':'.join(f'{n:02x}' for n in secrets.token_bytes(5)),'IsolateFromHost':True,'PortForward':[]}],
      'Serial':[{'Mode':'Terminal','Target':'Auto'}]}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--image',type=Path,required=True);p.add_argument('--image-sha512',default=IMAGE_SHA512)
    p.add_argument('--commit',required=True);p.add_argument('--output',type=Path,required=True)
    p.add_argument('--rnkbins',type=Path,required=True,help='build-rnk.sh output, including checksum manifest')
    p.add_argument('--qemu-img',default='qemu-img');p.add_argument('--genisoimage',default='genisoimage')
    p.add_argument('--native-only',action='store_true');p.add_argument('--boot-smoke',action='store_true',help='offline boot validation only, do not provision packages')
    p.add_argument('--password-file',type=Path,help='Read an owner-provided initial console password from a mode 0600 file (never copied into bundle)')
    p.add_argument('--zip',action='store_true')
    a=p.parse_args()
    if len(a.commit)!=40 or any(c not in '0123456789abcdef' for c in a.commit):p.error('exact lowercase 40-hex commit required')
    if a.output.suffix!='.utm' or a.output.exists():p.error('use a new directory ending in .utm')
    if digest(a.image,'sha512')!=a.image_sha512:raise RuntimeError('Debian image hash mismatch')
    names=['rnkprefix','rnkfields','rnkmodel','holocron','bpp-session','rnk_tokens.bpp']
    subprocess.run(['sha256sum','-c','SHA256SUMS'],cwd=a.rnkbins,check=True)
    for n in names[:-1]:
        with (a.rnkbins/n).open('rb') as f:h=f.read(20)
        if h[:6]!=b'\x7fELF\x02\x01' or int.from_bytes(h[18:20],'little')!=183:raise RuntimeError('Not an AArch64 ELF: '+n)
    if a.password_file:
        if a.password_file.stat().st_mode & 0o077:raise RuntimeError('password-file must be private (0600)')
        password=a.password_file.read_text().rstrip('\n')
    else:password=getpass('Set first-boot local console password (12+ characters): ')
    if len(password)<12 or '\n' in password:raise ValueError('Use at least 12 characters, no newline')
    hashed=subprocess.run(['openssl','passwd','-6','-stdin'],input=password+'\n',text=True,capture_output=True,check=True).stdout.strip()
    del password
    data=a.output/'Data';data.mkdir(parents=True)
    shutil.copyfile(a.image,data/'guest.qcow2')
    subprocess.run([a.qemu_img,'resize',str(data/'guest.qcow2'),'12G'],check=True)
    # Store the observed image identity alongside the bundle, not the credential hash.
    seed=a.output.with_suffix('.seed')
    seed.mkdir()
    native_dir=seed/'arm64-rnk';native_dir.mkdir()
    for n in names+['SHA256SUMS']:shutil.copyfile(a.rnkbins/n,native_dir/n)
    # The proof runs inside the guest, without network or Python NumPy dependencies.
    firstboot='''#!/bin/bash
set -euo pipefail
echo HERMES_ARM64_BOOT_BEGIN
mountpoint=/run/hermes-seed
mkdir -p "$mountpoint" /usr/local/lib/hermes-arm64 /var/lib/hermes-guest
mount -o ro LABEL=cidata "$mountpoint" || mount -o ro LABEL=CIDATA "$mountpoint"
cp "$mountpoint"/arm64-rnk/* /usr/local/lib/hermes-arm64/
umount "$mountpoint"
cd /usr/local/lib/hermes-arm64
sha256sum -c SHA256SUMS
chmod 755 rnkprefix rnkfields rnkmodel holocron bpp-session
printf '%s\\n' '{"x":[[0,0,0,0,0,0,0,0],[1,0,0,0,0,0,0,0]],"mode":"rnk-exact"}' | ./rnkmodel rnk_tokens.bpp > /var/lib/hermes-guest/rnk-proof.json
python3 - <<'PYS'
import json
from fractions import Fraction
d=json.load(open('/var/lib/hermes-guest/rnk-proof.json'))
assert d['exact_alpha'][0]==['0','0','0','0','1']
assert all(sum(map(Fraction,row))==1 for row in d['exact_alpha'])
print('HERMES_ARM64_NATIVE_RNK_OK',d['exact_alpha'])
PYS
printf 'ARM64 RNK boot proof passed\\n' >/var/lib/hermes-guest/status
chmod 644 /var/lib/hermes-guest/status /var/lib/hermes-guest/rnk-proof.json
'''
    if not a.boot_smoke:firstboot+='\n/usr/local/sbin/hermes-guest-install '+a.commit+(' --native-only' if a.native_only else '')+'\n'
    user_data={'hostname':'hermes-arm64','manage_etc_hosts':True,'disable_root':True,
      'ssh_pwauth':False,'users':[{'name':'hermes','shell':'/bin/bash','groups':['sudo'],'sudo':'ALL=(ALL) NOPASSWD:ALL','lock_passwd':False,'passwd':hashed}],
      'write_files':[{'path':'/usr/local/sbin/hermes-guest-install','permissions':'0755','content':(BASE/'guest-install.sh').read_text()},
                     {'path':'/usr/local/sbin/hermes-firstboot','permissions':'0755','content':firstboot}],
      'runcmd':[['/usr/local/sbin/hermes-firstboot']]}
    (seed/'user-data').write_text('#cloud-config\n'+json.dumps(user_data,indent=2)+'\n')
    (seed/'meta-data').write_text('instance-id: '+str(uuid.uuid4())+'\nlocal-hostname: hermes-arm64\n')
    subprocess.run([a.genisoimage,'-quiet','-output',str(data/'seed.iso'),'-volid','cidata','-joliet','-rock',str(seed)],check=True)
    with (a.output/'config.plist').open('wb') as f:plistlib.dump(config(data),f)
    shutil.rmtree(seed)
    manifest={'image_sha512':a.image_sha512,'git_commit':a.commit,'mode':'boot-smoke' if a.boot_smoke else 'native-only' if a.native_only else 'native-and-agent',
              'disk_sha256':digest(data/'guest.qcow2','sha256'),'seed_sha256':digest(data/'seed.iso','sha256')}
    (a.output.with_suffix('.manifest.json')).write_text(json.dumps(manifest,indent=2)+'\n')
    if a.zip:
        with zipfile.ZipFile(a.output.with_suffix('.utm.zip'),'w',compression=zipfile.ZIP_DEFLATED,compresslevel=1) as z:
            for path in sorted(a.output.rglob('*')):
                if path.is_file():z.write(path,arcname=str(Path(a.output.name)/path.relative_to(a.output)))
    print(a.output,manifest)

if __name__=='__main__':main()
