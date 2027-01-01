using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Management;

[ComImport,Guid("BCDE0395-E52F-467C-8E3D-C4579291692E")] class Enumerator {}
[ComImport,Guid("A95664D2-9614-4F35-A746-DE8DB63617E6"),InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface Devices { void Enum(int flow,int mask,out object col); void Default(int flow,int role,out Device dev); }
[ComImport,Guid("D666063F-1587-4E43-81F1-B948E807363F"),InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface Device { void Activate(ref Guid iid,int ctx,IntPtr p,[MarshalAs(UnmanagedType.IUnknown)]out object val); }
[ComImport,Guid("5CDF2C82-841E-4546-9722-0CF74078229A"),InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface Endpoint {
 void Register(IntPtr p);void Unregister(IntPtr p);void Channels(out uint count);
 void SetDB(float f,IntPtr ctx);void Set(float f,IntPtr ctx);void GetDB(out float f);void Get(out float f);
 void ChannelDB(uint c,float f,IntPtr ctx);void SetChannel(uint c,float f,IntPtr ctx);
 void ChannelDBGet(uint c,out float f);void Channel(uint c,out float f);
 void SetMute(bool b,IntPtr ctx);void GetMute(out bool b);
}
[ComImport,Guid("77AA99A0-1BD6-484F-8BC7-2C654C9A9B6F"),InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface Manager {void A();void B();void Sessions(out Sessions list);}
[ComImport,Guid("E2F5BB11-0570-40CA-ACDD-3AA01277DEE8"),InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface Sessions {void Count(out int n);void Item(int i,out Session s);}
[ComImport,Guid("F4B1A599-7266-4319-A8CA-E70ACB11E8CD"),InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface Session {void State(out int n);void A();void B();void C();void D();void E();void F();void G();void H();}
[ComImport,Guid("BFB7FF88-7239-4FC9-8FA2-07C950BE9C6D"),InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface Session2 {
 void State(out int n);void A();void B();void C();void D();void E();void F();void G();void H();
 void I();void J();void Pid(out uint p);
}
[ComImport,Guid("87CE5498-68D6-44E5-9215-6DA47EF883D8"),InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface Simple {void Set(float f,ref Guid ctx);void Get(out float f);}
class Audio {
 public static T Get<T>(int flow) {
  Devices all=(Devices)new Enumerator();Device dev;all.Default(flow,1,out dev);
  try{Guid g=typeof(T).GUID; object obj;dev.Activate(ref g,23,IntPtr.Zero,out obj);return (T)obj;}
  finally{Marshal.ReleaseComObject(dev);Marshal.ReleaseComObject(all);}
 }
 public static bool Level(string op,int value,Snapshot state){
  Endpoint ep=Get<Endpoint>(op=="mic"||op=="cough"?1:0);
  try{bool muted;ep.GetMute(out muted);float f;
   if(state!=null){if(op=="mic"){state.Mic=muted;state.MicOK=true;}
    else{ep.Get(out f);state.Volume=(int)Math.Round(f*100);state.Mute=muted;}}
   else if(op=="cough"){ep.SetMute(value==1,IntPtr.Zero);}
   else if(op=="volume"){ep.Set(value/100f,IntPtr.Zero);if(value>0&&muted)ep.SetMute(false,IntPtr.Zero);}
   else ep.SetMute(!muted,IntPtr.Zero);return true;
  }finally{Marshal.ReleaseComObject(ep);}
 }
 public static bool Mixer(Snapshot state,string target="",int value=0){
  Manager m=Get<Manager>(0);Sessions list;m.Sessions(out list);bool done=false;
  try{int n;list.Count(out n);var seen=new HashSet<string>();
   for(int i=0;i<Math.Min(128,n);i++){
    Session s;list.Item(i,out s);try{
     int mode;s.State(out mode);if(mode==2)continue; uint pid;((Session2)s).Pid(out pid);if(pid==0)continue;
     string name=Process.GetProcessById((int)pid).ProcessName;Simple v=(Simple)s;float f;
     if(state!=null&&seen.Add(name)){v.Get(out f);state.Mix.Add(new {Name=name,Volume=(int)Math.Round(f*100)});}
     if(state==null&&target==name){Guid g=Guid.Empty;v.Set(value/100f,ref g);done=true;}
    }catch{}finally{Marshal.ReleaseComObject(s);}
   }
  }finally{Marshal.ReleaseComObject(list);Marshal.ReleaseComObject(m);}return done;
 }
}
class Light {
 [StructLayout(LayoutKind.Sequential, CharSet=CharSet.Unicode)] struct Physical {
  public IntPtr Handle;[MarshalAs(UnmanagedType.ByValTStr,SizeConst=128)] public string Name;
 }
 [DllImport("user32.dll")]static extern IntPtr MonitorFromPoint(System.Drawing.Point pt,uint flags);
 [DllImport("dxva2.dll")]static extern bool GetNumberOfPhysicalMonitorsFromHMONITOR(IntPtr m,out uint count);
 [DllImport("dxva2.dll")]static extern bool GetPhysicalMonitorsFromHMONITOR(IntPtr m,uint count,[Out]Physical[] list);
 [DllImport("dxva2.dll")]static extern bool DestroyPhysicalMonitors(uint count,[In]Physical[] list);
 [DllImport("dxva2.dll")]static extern bool GetMonitorBrightness(IntPtr h,out uint min,out uint current,out uint max);
 [DllImport("dxva2.dll")]static extern bool SetMonitorBrightness(IntPtr h,uint value);
 public static int Change(int value=-1){
  try{string cls=value<0?"WmiMonitorBrightness":"WmiMonitorBrightnessMethods";
   using(var q=new ManagementObjectSearcher(@"root\wmi","SELECT * FROM "+cls+" WHERE Active=TRUE"))
   using(var items=q.Get())foreach(ManagementObject x in items)using(x){
    if(value<0)return Convert.ToInt32(x["CurrentBrightness"]);
    var r=x.InvokeMethod("WmiSetBrightness",new object[]{(uint)0,(byte)value});
    if(Convert.ToUInt32(r)==0)return value;
   }
  }catch{}
  try{IntPtr monitor=MonitorFromPoint(new System.Drawing.Point(0,0),1);uint n;
   if(!GetNumberOfPhysicalMonitorsFromHMONITOR(monitor,out n)||n==0||n>32)return -1;
   var list=new Physical[n];if(!GetPhysicalMonitorsFromHMONITOR(monitor,n,list))return -1;
   try{foreach(var p in list){uint a,b,c;if(GetMonitorBrightness(p.Handle,out a,out b,out c)&&c>a){
    if(value<0)return(int)Math.Round(100.0*(b-a)/(c-a));
    if(SetMonitorBrightness(p.Handle,a+(uint)Math.Round((c-a)*value/100.0)))return value;
   }}}finally{DestroyPhysicalMonitors(n,list);}
  }catch{}
  return -1;
 }
}
