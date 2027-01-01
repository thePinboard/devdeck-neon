using System;
using System.IO;
using System.Text;
using System.Diagnostics;
using System.Threading;
using System.Runtime.InteropServices;
using System.Collections.Generic;
using System.Linq;
using System.Drawing;
using System.Windows.Forms;
using System.Web.Script.Serialization;
using Windows.Foundation;
using Windows.Storage.Streams;
using Windows.Media.Control;
using Player=Windows.Media.Control.GlobalSystemMediaTransportControlsSession;
using ManagerType=Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager;
class Snapshot {
 public int Volume=-1,Brightness=-1,CPU=-1,RAM=-1,GPU=-1;
 public string Cover="",Title="",Artist="",Source="",App="";
 public bool Mute,Mic,MicOK,Playing,Media;
 public double Position,Duration;
 public List<object> Mix=new List<object>();
 public List<string> Players=new List<string>();
}
class Play {
 static string lastTitle="",cached="";
 static string Cover(IRandomAccessStreamReference art,string id) {
  if(id==lastTitle)return cached;
  cached="";lastTitle=id;if(art==null)return "";
  try{
   var stream=Wait(art.OpenReadAsync());
   try{
    if(stream.Size==0||stream.Size>3000000)return "";
    using(var reader=new DataReader(stream.GetInputStreamAt(0))){
     var op=reader.LoadAsync((uint)stream.Size);for(int i=0;i<45&&op.Status==AsyncStatus.Started;i++)Thread.Sleep(10);
     if(op.Status!=AsyncStatus.Completed)return "";
     byte[] bytes=new byte[op.GetResults()];reader.ReadBytes(bytes);
     using(var src=new MemoryStream(bytes))using(var img=Image.FromStream(src,false,true))
     using(var thumb=new Bitmap(img,new Size(72,72)))using(var b=new MemoryStream()){
      thumb.Save(b,System.Drawing.Imaging.ImageFormat.Jpeg);cached=Convert.ToBase64String(b.ToArray());
     }
    }
   }finally{stream.Dispose();}
  }catch{}
  return cached;
 }
 static ManagerType manager;static string chosen="";
 static T Wait<T>(IAsyncOperation<T> operation) {
  for(int n=0;n<100&&operation.Status==AsyncStatus.Started;n++)Thread.Sleep(10);
  if(operation.Status!=AsyncStatus.Completed)throw new TimeoutException();
  return operation.GetResults();
 }
 static Player Get(Snapshot s=null) {
  if(manager==null)manager=Wait(ManagerType.RequestAsync());
  var all=manager.GetSessions();
  if(s!=null)foreach(var p in all)if(!s.Players.Contains(p.SourceAppUserModelId))s.Players.Add(p.SourceAppUserModelId);
  foreach(var p in all)if(p.SourceAppUserModelId==chosen)return p;
  chosen="";return manager.GetCurrentSession();
 }
 public static void Read(Snapshot s) {
  try{Player p=Get(s);if(p==null)return;
   s.Media=true;s.Source=p.SourceAppUserModelId;s.Playing=p.GetPlaybackInfo().PlaybackStatus==GlobalSystemMediaTransportControlsSessionPlaybackStatus.Playing;
   var t=p.GetTimelineProperties();s.Duration=Math.Max(0,t.EndTime.TotalSeconds);
   s.Position=Math.Max(0,t.Position.TotalSeconds);
   if(s.Playing&&s.Duration>0)s.Position=Math.Min(s.Duration,s.Position+Math.Max(0,(DateTimeOffset.UtcNow-t.LastUpdatedTime).TotalSeconds));
   var meta=Wait(p.TryGetMediaPropertiesAsync());s.Title=meta.Title??"";s.Artist=meta.Artist??"";s.Cover=Cover(meta.Thumbnail,s.Source+"|"+s.Artist+"|"+s.Title);
  }catch{manager=null;}
 }
 public static bool Command(string key,int value,string name) {
  try{
   if(key=="source"){chosen=name;return Get()!=null;}
   Player p=Get();if(p==null)return false;
   switch(key){
    case "play":return Wait(p.TryTogglePlayPauseAsync());case "prev":return Wait(p.TrySkipPreviousAsync());
    case "next":return Wait(p.TrySkipNextAsync());case "stop":return Wait(p.TryStopAsync());
    default:var t=p.GetTimelineProperties();
    double x=key=="seek"?value:t.Position.TotalSeconds+(key=="forward"?10:-10);
    if(t.EndTime.TotalSeconds>0)x=Math.Min(t.EndTime.TotalSeconds,x);
    return Wait(p.TryChangePlaybackPositionAsync(TimeSpan.FromSeconds(Math.Max(0,x)).Ticks));
   }
  }catch{return false;}
 }
}
class Request {public string Op{get;set;}public string Text{get;set;}public int X{get;set;}public int Y{get;set;}}
class Bridge {
 [StructLayout(LayoutKind.Sequential)]struct Input{public uint type;public Data data;}
 [StructLayout(LayoutKind.Explicit)]struct Data{[FieldOffset(0)]public Key k;[FieldOffset(0)]public Mouse m;}
 [StructLayout(LayoutKind.Sequential)]struct Key{public ushort vk,scan;public uint flags,time;public IntPtr info;}
 [StructLayout(LayoutKind.Sequential)]struct Mouse{public int x,y;public uint value,flags,time;public IntPtr info;}
 [DllImport("user32.dll")]static extern uint SendInput(uint count,Input[] inputs,int size);
 [DllImport("user32.dll")]static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")]static extern uint GetWindowThreadProcessId(IntPtr handle,out int pid);
 [DllImport("user32.dll")]static extern bool LockWorkStation();
 [DllImport("kernel32.dll")]static extern bool GetSystemTimes(out long idle,out long kernel,out long user);
 [StructLayout(LayoutKind.Sequential)]struct Memory{public uint len,load;public ulong a,b,c,d,e,f,g;}
 [DllImport("kernel32.dll")]static extern bool GlobalMemoryStatusEx(ref Memory s);
 static long idle,total;
 static volatile int gpu=-1;
 static void GPU(){
  try{var engines=new PerformanceCounterCategory("GPU Engine");
   while(true){var counters=engines.GetInstanceNames().Where(n=>n.EndsWith("engtype_3D")).Take(100).Select(n=>new PerformanceCounter("GPU Engine","Utilization Percentage",n,true)).ToArray();
    try{foreach(var c in counters)c.NextValue();Thread.Sleep(1200);if(counters.Length>0)gpu=(int)Math.Min(100,Math.Round(counters.Sum(c=>c.NextValue())));}
    finally{foreach(var c in counters)c.Dispose();}Thread.Sleep(4500);
   }
  }catch{gpu=-1;}
 }
 static volatile Snapshot latest=new Snapshot();static volatile string drop="";
 static Control gui;static NotifyIcon tray;static string exe=Path.Combine(AppDomain.CurrentDomain.BaseDirectory,"DevDeck.exe");
 static void Collect(){
  int count=0,light=-1;
  for(;;){
   var s=new Snapshot();s.GPU=gpu;
   try{int pid;GetWindowThreadProcessId(GetForegroundWindow(),out pid);using(var p=Process.GetProcessById(pid))s.App=p.ProcessName;}catch{}
   long i,k,u;if(GetSystemTimes(out i,out k,out u)&&k+u>total){s.CPU=(int)Math.Round(100.0*(1-(double)(i-idle)/(k+u-total)));idle=i;total=k+u;}
   Memory m=new Memory{len=(uint)Marshal.SizeOf(typeof(Memory))};if(GlobalMemoryStatusEx(ref m))s.RAM=(int)m.load;
   try{Audio.Level("volume",0,s);}catch{}try{Audio.Level("mic",0,s);}catch{}try{Audio.Mixer(s);}catch{}
   if(count++%4==0)light=Light.Change();s.Brightness=light;
   try{Play.Read(s);}catch{} latest=s;Thread.Sleep(950);
  }
 }
 static bool Send(List<Input> a){return a.Count>0&&SendInput((uint)a.Count,a.ToArray(),Marshal.SizeOf(typeof(Input)))==a.Count;}
 static Input Keyboard(ushort key,bool up,bool unicode=false){
  uint flags=up?2u:0u;if(unicode)flags|=4;else if((key>=33&&key<=46)||key==91||key>=173&&key<=179)flags|=1;
  return new Input{type=1,data=new Data{k=new Key{vk=unicode?(ushort)0:key,scan=unicode?key:(ushort)0,flags=flags}}};
 }
 static bool Chord(params ushort[] keys){
  var a=new List<Input>();foreach(var k in keys)a.Add(Keyboard(k,false));foreach(var k in keys.Reverse())a.Add(Keyboard(k,true));return Send(a);
 }
 static Input MouseEvent(int x,int y,int data,uint flags){return new Input{data=new Data{m=new Mouse{x=x,y=y,value=unchecked((uint)data),flags=flags}}};}
 static void Picker(bool files){
  if(files){using(var dlg=new OpenFileDialog{CheckFileExists=true,DereferenceLinks=false}){if(dlg.ShowDialog()==DialogResult.OK)drop=dlg.FileName;}return;}
  Form form=new Form{Text="DevDeck  ·  Drag & Drop",TopMost=true,AllowDrop=true,Width=420,Height=210,BackColor=Color.FromArgb(21,28,40),StartPosition=FormStartPosition.CenterScreen};
  form.Controls.Add(new Label{Dock=DockStyle.Fill,TextAlign=ContentAlignment.MiddleCenter,ForeColor=Color.Aquamarine,Font=new Font("Segoe UI",15),Text="↓    App  /  File  /  Folder"});
  form.DragEnter+=(o,e)=>{if(e.Data.GetDataPresent(DataFormats.FileDrop))e.Effect=DragDropEffects.Copy;};
  form.DragDrop+=(o,e)=>{var items=(string[])e.Data.GetData(DataFormats.FileDrop);if(items!=null&&items.Length>0)drop=items[0];form.Close();};
  form.Show();
 }
 static bool Run(Request q){
  var x=q.X;var y=q.Y;var op=q.Op;var txt=q.Text??"";
  switch(op){
  case "pick":case "drop":gui.BeginInvoke(new Action(()=>Picker(op=="pick")));return true;
  case "sound":new System.Media.SoundPlayer(txt).Play();return true;
  case "cough":case "mic":case "mute":case "volume":return Audio.Level(op,x,null);
  case "mix":return Audio.Mixer(null,txt,x);
  case "brightness":return Light.Change(x)>=0;
  case "keys":return Chord(txt.Split(',').Select(UInt16.Parse).ToArray());
  case "text":var a=new List<Input>();foreach(char ch in txt.Replace("\r","")){
   bool unicode=ch!='\n'&&ch!='\t';ushort key=ch=='\n'?(ushort)13:(ushort)ch;a.Add(Keyboard(key,false,unicode));a.Add(Keyboard(key,true,unicode));}return Send(a);
  case "mouse.move":return Send(new List<Input>{MouseEvent(x,y,0,1)});
  case "mouse.scroll":return Send(new List<Input>{MouseEvent(0,0,y*120,0x800)});
  case "mouse.left":case "mouse.right":return Send(new List<Input>{MouseEvent(0,0,0,op=="mouse.left"?2u:8u),MouseEvent(0,0,0,op=="mouse.left"?4u:16u)});
  case "lock":return LockWorkStation();
  case "sleep":return Application.SetSuspendState(PowerState.Suspend,false,false);
  case "play":case "prev":case "next":case "stop":case "seek":case "forward":case "rewind":case "source":
   try{if(Play.Command(op,x,txt))return true;}catch{}
   if(op=="play"||op=="prev"||op=="next"||op=="stop")return Chord((ushort)(op=="play"?179:op=="prev"?177:op=="next"?176:178));
   return false;
  }return false;
 }
 static void Pipe(){
  var json=new JavaScriptSerializer();string line;
  while((line=Console.ReadLine())!=null){
   try{Request q=json.Deserialize<Request>(line);var ok=q.Op=="status"||Run(q);string path=drop;
    if(q.Op=="status")drop="";
    Console.WriteLine(json.Serialize(new {OK=ok,State=q.Op=="status"?latest:null,Drop=q.Op=="status"?path:""}));}
   catch{Console.WriteLine("{\"OK\":false}");}
   Console.Out.Flush();
  }Application.Exit();
 }
 [STAThread]static void Main(){
  Console.SetIn(new StreamReader(Console.OpenStandardInput(),new UTF8Encoding(false)));Console.SetOut(new StreamWriter(Console.OpenStandardOutput(),new UTF8Encoding(false)){AutoFlush=true});
  Application.EnableVisualStyles();gui=new Control();var h=gui.Handle;
  tray=new NotifyIcon{Text="DevDeck  ·  8765",Icon=Icon.ExtractAssociatedIcon(exe)??SystemIcons.Application,Visible=true};
  var menu=new ContextMenuStrip();menu.Items.Add("DevDeck Studio",null,(s,e)=>Process.Start(exe));
  menu.Items.Add("Exit",null,(s,e)=>{Console.WriteLine("{\"Exit\":true}");Console.Out.Flush();Application.Exit();});
  tray.ContextMenuStrip=menu;tray.DoubleClick+=(s,e)=>Process.Start(exe);
  new Thread(GPU){IsBackground=true}.Start();new Thread(Collect){IsBackground=true}.Start();new Thread(Pipe){IsBackground=true}.Start();
  Application.Run();tray.Visible=false;tray.Dispose();
 }
}
