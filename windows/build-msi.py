"""Create user-scoped x64 MSI from a managed application build using wixl."""
from pathlib import Path
import gzip, shutil, subprocess, uuid, xml.etree.ElementTree as ET
root=Path(__file__).resolve().parents[1]
dist=root/'dist';dist.mkdir(exist_ok=True)
stage=dist/'msi';stage.mkdir(exist_ok=True)
payload=root/'agent'/'payload'
for name in ['Browser','Lizenzen']:
    shutil.copytree(payload/name,stage/name,dirs_exist_ok=True)
shutil.copy2(payload/'DevDeck.Bridge.exe',stage)
(stage/'DevDeck.Media.exe').write_bytes(gzip.decompress((payload/'DevDeck.Media.exe.gz').read_bytes()))
shutil.copy2(root/'windows'/'DevDeck.ico',stage)
upgrade='DBD32633-DA9D-41DA-A353-0AAC0E340D63'
def uid(s):return str(uuid.uuid5(uuid.UUID(upgrade),s)).upper()
def e(parent,tag,**kw):return ET.SubElement(parent,tag,kw)
wix=ET.Element("Wix",xmlns="http://schemas.microsoft.com/wix/2006/wi")
p=e(wix,'Product',Id=uid('release-1.1.0'),Name='DevDeck Neon',Language='1031',Version='1.1.0',Manufacturer='DevDeck',UpgradeCode=upgrade)
e(p,'Package',InstallerVersion='500',Compressed='yes',InstallScope='perUser',Description='DevDeck Neon 1.1.0 x64')
e(p,'Media',Id='1',Cabinet='DevDeck.cab',EmbedCab='yes')
e(p,'Icon',Id='DevDeck.ico',SourceFile='DevDeck.ico')
e(p,'Property',Id='ARPPRODUCTICON',Value='DevDeck.ico')
e(p,'Property',Id='ARPNOMODIFY',Value='1')
e(p,'MajorUpgrade',DowngradeErrorMessage='Es ist bereits eine neuere Version installiert.')
t=e(p,'Directory',Id='TARGETDIR',Name='SourceDir')
d=e(t,'Directory',Id='LocalAppDataFolder')
programs=e(d,'Directory',Id='ProgramsDir',Name='Programs')
folder=e(programs,'Directory',Id='INSTALLDIR',Name='DevDeck Neon')
e(t,'Directory',Id='DesktopFolder')
e(t,'Directory',Id='ProgramMenuFolder')
feature=e(p,'Feature',Id='Complete',Title='DevDeck Neon',Level='1')
def comp(directory,ident):
    c=e(directory,'Component',Id=ident,Guid=uid(ident),Win64='yes')
    e(feature,'ComponentRef',Id=ident)
    e(c,'RegistryValue',Root='HKCU',Key='Software\\DevDeck\\Neon',Name=ident,Type='integer',Value='1',KeyPath='yes')
    return c
def item(directory,f,ident):
    c=comp(directory,'cmp'+ident)
    e(c,'File',Id=ident,Name=f.name,Source=f.relative_to(stage).as_posix(),DiskId='1')
for f in ['DevDeck.exe','DevDeck.Bridge.exe','DevDeck.Media.exe']:
    item(folder,stage/f,f.replace('.',''))
for name in ['Browser','Lizenzen']:
    target=e(folder,'Directory',Id=name+'Folder',Name=name)
    for f in sorted((stage/name).iterdir()):
        if f.is_file():item(target,f,name+''.join(ch if ch.isalnum() else '_' for ch in f.name))
c=comp(folder,'UserShortcuts')
for target in ['ProgramMenuFolder','DesktopFolder']:
    e(c,'Shortcut',Id='lnk'+target,Directory=target,Name='DevDeck Neon',Target='[#DevDeckexe]',WorkingDirectory='INSTALLDIR',Icon='DevDeck.ico',IconIndex='0',Description='Android mit diesem PC verbinden')
e(c,'RemoveFolder',Id='RemoveNeon',On='uninstall')
ET.indent(wix,space='  ')
ET.ElementTree(wix).write(stage/'DevDeck.wxs',encoding='utf-8',xml_declaration=True)
subprocess.run(['wixl','-a','x64','-o',str(dist/'DevDeck-Neon-1.1.0-x64.msi'),'DevDeck.wxs'],cwd=stage,check=True)

# Remove only the runtime-generated manifest on uninstall.
msi=dist/'DevDeck-Neon-1.1.0-x64.msi'
subprocess.run(['msibuild',str(msi),'-q',"INSERT INTO `RemoveFile` (`FileKey`,`Component_`,`FileName`,`DirProperty`,`InstallMode`) VALUES ('NativeManifest','UserShortcuts','DDMEDIA.JSN|app.devdeck.media.json','INSTALLDIR',2)"],check=True)
