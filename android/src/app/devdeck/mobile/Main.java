package app.devdeck.mobile;
import android.app.*;
import android.content.*;
import android.content.pm.PackageManager;
import android.os.*;
import android.view.*;
import android.webkit.*;
import android.widget.FrameLayout;
import org.json.*;
import okhttp3.*;
import java.util.*;
import java.io.*;
import java.net.*;
import java.nio.charset.StandardCharsets;

public final class Main extends Activity {
  final Handler ui=new Handler(Looper.getMainLooper());
  final String LAN="android.permission.ACCESS_LOCAL_NETWORK";
  final String ORIGIN="https://devdeck.invalid/";
  SharedPreferences prefs;
  WebView web;
  Vault vault;
  JSONArray pcs=new JSONArray();
  JSONObject current;
  WebSocket socket;
  OkHttpClient client;
  boolean running,loaded,demo,active,verified,asking,dimmed,stopped;
  int generation,attempt;
  long last;
  String scanTitle,scanBack;
  Runnable afterLAN;
  static JSONObject obj(Object...pairs){
    JSONObject o=new JSONObject();try{for(int i=0;i<pairs.length;i+=2)o.put((String)pairs[i],pairs[i+1]);}catch(Exception ignored){}return o;
  }
  void event(JSONObject o){
    if(web==null||isDestroyed()||!loaded)return;
    String b=android.util.Base64.encodeToString(o.toString().getBytes(StandardCharsets.UTF_8),android.util.Base64.NO_WRAP);
    web.evaluateJavascript("eventFromPC(JSON.parse(decodeURIComponent(escape(atob('"+b+"')))))",null);
  }
  void note(String text){event(obj("Type","note","Text",text));}
  void fail(String text){event(obj("Type","failure","Error",text));}
  void list(){
    JSONArray publicList=new JSONArray();
    for(int i=0;i<pcs.length();i++){JSONObject p=pcs.optJSONObject(i);publicList.put(obj("Name",p.optString("Host"),"IP",p.optString("IP")));}
    event(obj("Type","profiles","List",publicList));
  }
  void load(){
    if(!verified||web!=null)return;
    try{pcs=vault.load();}catch(Exception e){pcs=new JSONArray();}
    web=new WebView(this);web.setBackgroundColor(0xff060609);
    WebSettings settings=web.getSettings();settings.setJavaScriptEnabled(true);settings.setDomStorageEnabled(true);
    settings.setAllowFileAccess(false);settings.setAllowContentAccess(false);settings.setAllowFileAccessFromFileURLs(false);settings.setAllowUniversalAccessFromFileURLs(false);
    settings.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);settings.setJavaScriptCanOpenWindowsAutomatically(false);
    web.setWebViewClient(new WebViewClient(){
      @Override public boolean shouldOverrideUrlLoading(WebView w,WebResourceRequest r){return true;}
      @Override public WebResourceResponse shouldInterceptRequest(WebView w,WebResourceRequest req){
        String url=req.getUrl().toString();
        if(url.startsWith(ORIGIN)){
          String file=url.substring(ORIGIN.length());
          if(file.matches("[A-Za-z0-9._-]+\\.(js|html|ttf|css|svg|png)")){
            String mime=file.endsWith(".png")?"image/png":file.endsWith(".js")?"application/javascript":file.endsWith(".css")?"text/css":file.endsWith(".svg")?"image/svg+xml":file.endsWith(".ttf")?"font/ttf":"text/html";
            try{
              Map<String,String> headers=new HashMap<>();
              headers.put("Content-Security-Policy","default-src 'self'; connect-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; frame-src 'none'; base-uri 'none'; form-action 'none'; object-src 'none'");
              headers.put("Cache-Control","no-store");
              return new WebResourceResponse(mime,mime.startsWith("text/")||mime.contains("javascript")?"utf-8":null,200,"OK",headers,getAssets().open(file));
            }catch(IOException ignored){}
          }
        }
        return new WebResourceResponse("text/plain","utf-8",403,"Blocked",Collections.emptyMap(),new ByteArrayInputStream(new byte[0]));
      }
    });
    web.addJavascriptInterface(new Controls(),"DevDeck");
    FrameLayout frame=new FrameLayout(this);
    frame.setOnApplyWindowInsetsListener((v,in)->{
      int left=in.getSystemWindowInsetLeft(),right=in.getSystemWindowInsetRight(),top=in.getSystemWindowInsetTop(),bottom=in.getSystemWindowInsetBottom();
      if(Build.VERSION.SDK_INT>=28&&in.getDisplayCutout()!=null){
        DisplayCutout c=in.getDisplayCutout();left=Math.max(left,c.getSafeInsetLeft());right=Math.max(right,c.getSafeInsetRight());top=Math.max(top,c.getSafeInsetTop());bottom=Math.max(bottom,c.getSafeInsetBottom());
      }
      frame.setPadding(left,top,right,bottom);return in;
    });
    frame.addView(web);setContentView(frame);power();web.loadUrl(ORIGIN+"index.html");
  }
  void initialize(){
    list();int i=prefs.getInt("selected",0);if(i<0||i>=pcs.length())i=0;
    current=pcs.optJSONObject(i);event(obj("Type","ready","ID",current==null?"":current.optString("FP"),"Host",current==null?"":current.optString("Host")));
    if(current!=null)lan(this::connect);
  }
  void immersive(){
    if(Build.VERSION.SDK_INT>=30){
      WindowInsetsController c=getWindow().getInsetsController();if(c!=null){c.setSystemBarsBehavior(WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE);c.hide(WindowInsets.Type.systemBars());}
    }else getWindow().getDecorView().setSystemUiVisibility(5894);
  }
  protected void onCreate(Bundle b){
    super.onCreate(b);getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
    prefs=getSharedPreferences("private",MODE_PRIVATE);vault=new Vault(prefs);
    if(Build.VERSION.SDK_INT>=33)getOnBackInvokedDispatcher().registerOnBackInvokedCallback(android.window.OnBackInvokedDispatcher.PRIORITY_DEFAULT,this::back);
  }
  void unlock(){
    if(asking)return;
    if(prefs.getBoolean("unlock",false)&&!verified){
      KeyguardManager km=getSystemService(KeyguardManager.class);
      Intent intent=km.createConfirmDeviceCredentialIntent("DevDeck",null);
      if(intent!=null){asking=true;startActivityForResult(intent,7);return;}
      prefs.edit().putBoolean("unlock",false).apply();
    }
    verified=true;load();if(web!=null)web.setVisibility(View.VISIBLE);
  }
  protected void onResume(){
    super.onResume();running=true;boolean before=loaded;unlock();immersive();power();
    if(web!=null)web.onResume();
    if(before&&!asking&&current!=null&&socket==null&&!demo&&!stopped&&afterLAN==null&&permitted())connect();
  }
  protected void onPause(){
    running=false;ui.removeCallbacks(dim);disconnect();if(web!=null)web.onPause();super.onPause();
  }
  protected void onStop(){super.onStop();if(!asking&&prefs.getBoolean("unlock",false)){verified=false;if(web!=null)web.setVisibility(View.INVISIBLE);}}
  protected void onDestroy(){disconnect();ui.removeCallbacksAndMessages(null);if(web!=null){web.removeJavascriptInterface("DevDeck");web.destroy();web=null;}super.onDestroy();}
  public void onWindowFocusChanged(boolean focus){super.onWindowFocusChanged(focus);if(focus)immersive();}
  void back(){if(web==null){finish();return;}web.evaluateJavascript("typeof back==='function' && back()",v->{if(!"true".equals(v))moveTaskToBack(true);});}
  @Override public void onBackPressed(){back();}
  void brightness(float v){WindowManager.LayoutParams lp=getWindow().getAttributes();lp.screenBrightness=v;getWindow().setAttributes(lp);}
  Runnable dim=()->{if(running&&prefs.getBoolean("dim",true)){brightness(.08f);dimmed=true;}};
  void power(){
    if(prefs.getBoolean("awake",true))getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);else getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
    if(dimmed){brightness(-1);dimmed=false;}
    ui.removeCallbacks(dim);ui.postDelayed(dim,180000);
  }
  @Override public void onUserInteraction(){super.onUserInteraction();power();}
  boolean permitted(){return Build.VERSION.SDK_INT<37||checkSelfPermission(LAN)==PackageManager.PERMISSION_GRANTED;}
  void lan(Runnable r){
    if(permitted()){r.run();return;}
    afterLAN=r;requestPermissions(new String[]{LAN},2);
  }
  void camera(){
    if(checkSelfPermission(android.Manifest.permission.CAMERA)!=PackageManager.PERMISSION_GRANTED){requestPermissions(new String[]{android.Manifest.permission.CAMERA},1);return;}
    asking=true;startActivityForResult(new Intent(this,Scan.class).putExtra("title",scanTitle).putExtra("back",scanBack),3);
  }
  public void onRequestPermissionsResult(int code,String[] p,int[] grant){
    super.onRequestPermissionsResult(code,p,grant);
    if(grant.length==0||grant[0]!=PackageManager.PERMISSION_GRANTED){afterLAN=null;fail(code==1?"Kamera nicht freigegeben":"Lokales Netzwerk freigeben");return;}
    if(code==1)camera();else if(code==2){Runnable x=afterLAN;afterLAN=null;if(x!=null)x.run();}
  }
  protected void onActivityResult(int request,int result,Intent data){
    super.onActivityResult(request,result,data);asking=false;
    if(request==7){if(result!=RESULT_OK){finish();return;}verified=true;load();return;}
    if(request==3&&result==RESULT_OK&&data!=null)pairFrom(data.getStringExtra("value"));
  }
  void pairFrom(String raw){
    try{
      String[] parts=Wire.parse(raw);
      lan(()->{disconnect();demo=false;stopped=false;current=obj("IP",parts[1],"FP",parts[3],"Pair",parts[4]);attempt=0;note("Verbindung wird aufgebaut …");connect();});
    }catch(Exception e){note("QR-Code ungültig");}
  }
  void disconnect(){
    generation++;active=false;last=0;
    if(socket!=null){socket.cancel();socket=null;}
    if(client!=null){client.connectionPool().evictAll();client.dispatcher().executorService().shutdown();client=null;}
  }
  void lost(int id){
    if(generation!=id)return;
    disconnect();if(current==null||demo)return;
    if(current.has("Pair")){stopped=true;current=null;fail("Kopplung fehlgeschlagen · QR-Code erneuern");return;}
    event(obj("Type","offline"));int g=generation;
    if(running)ui.postDelayed(()->{if(generation==g&&running&&!demo&&!stopped)connect();},Math.min(8000,900*(++attempt)));
  }
  void connect(){
    if(!running||asking||!verified||current==null||demo||stopped||!permitted())return;
    disconnect();final int id=generation;
    String ip=current.optString("IP"),fp=current.optString("FP");
    JSONObject hello=obj("V",1,"Name",Build.MODEL,"Pair",current.optString("Pair"),"Token",current.optString("Token"));
    try{
      client=Wire.client(ip,fp);Request req=new Request.Builder().url("wss://"+ip+":8765/v1").build();
      socket=client.newWebSocket(req,new WebSocketListener(){
        public void onOpen(WebSocket ws,Response r){ws.send(hello.toString());}
        public void onMessage(WebSocket ws,String data){
          if(data.length()>1100000){ws.cancel();return;}
          try{JSONObject msg=new JSONObject(data);ui.post(()->{if(generation==id)receive(msg);});}catch(Exception ex){ws.cancel();}
        }
        public void onFailure(WebSocket ws,Throwable e,Response r){ui.post(()->lost(id));}
        public void onClosing(WebSocket ws,int c,String reason){ws.close(c,null);ui.post(()->lost(id));}
        public void onClosed(WebSocket ws,int c,String reason){ui.post(()->lost(id));}
      });
      ui.postDelayed(()->{if(id==generation&&!active)lost(id);},9000);
    }catch(Exception e){lost(id);}
  }
  void receive(JSONObject m){
    String type=m.optString("Type");
    try{
      if(type.equals("expired")||type.equals("revoked")){
        disconnect();stopped=true;current=null;fail(type.equals("expired")?"Code abgelaufen":"Zugriff widerrufen");return;
      }
      if(type.equals("hello")){
        String fp=current.getString("FP"),name=m.getString("Host"),token=m.optString("Token");
        if(current.has("Pair")){
          if(!token.matches("[A-Za-z0-9_-]{43}"))throw new IllegalArgumentException();
          current.remove("Pair");current.put("Token",token);
          for(int i=pcs.length()-1;i>=0;i--)if(fp.equals(pcs.getJSONObject(i).optString("FP")))pcs.remove(i);
          pcs.put(current);prefs.edit().putInt("selected",pcs.length()-1).apply();
        }
        current.put("Host",name);current.put("MAC",m.optString("MAC"));vault.save(pcs);list();attempt=0;
        event(obj("Type","hello","ID",fp,"Host",name));return;
      }
      if(type.equals("state")){active=true;last=SystemClock.elapsedRealtime();}
      if(type.equals("layout")||type.equals("state")||type.equals("result"))event(m);
    }catch(Exception e){disconnect();stopped=true;fail("Speichern fehlgeschlagen");}
  }
  final class Controls {
    @JavascriptInterface public void ready(){ui.post(()->{loaded=true;initialize();});}
    @JavascriptInterface public void scan(String title,String cancel){ui.post(()->{scanTitle=title;scanBack=cancel;lan(Main.this::camera);});}
    @JavascriptInterface public void pair(String raw){ui.post(()->pairFrom(raw));}
    @JavascriptInterface public void pauseDeck(){ui.post(()->{demo=true;disconnect();});}
    @JavascriptInterface public void send(String data){
      long got=SystemClock.elapsedRealtime();
      ui.post(()->{
        if(!active||!running||socket==null||!verified||got-last>3100||SystemClock.elapsedRealtime()-got>500||data.length()>5000||socket.queueSize()>8192){note("Offline");return;}
        if(!socket.send(data))lost(generation);
      });
    }
    @JavascriptInterface public void select(int i){ui.post(()->{if(pcs.optJSONObject(i)==null)return;disconnect();demo=false;stopped=false;prefs.edit().putInt("selected",i).apply();initialize();});}
    @JavascriptInterface public void forget(int i){ui.post(()->{if(pcs.optJSONObject(i)==null)return;disconnect();pcs.remove(i);demo=false;stopped=false;
      try{vault.save(pcs);}catch(Exception e){fail("Speichern fehlgeschlagen");return;}prefs.edit().putInt("selected",0).apply();initialize();});}
    @JavascriptInterface public void wake(int i){ui.post(()->{JSONObject p=pcs.optJSONObject(i);if(p==null)return;lan(()->new Thread(()->{
      try{Wire.wake(p.optString("MAC"));ui.post(()->note("Wake-on-LAN ✓"));}catch(Exception e){ui.post(()->note("Aktion nicht verfügbar"));}
    }).start());});}
    @JavascriptInterface public void pref(String k,boolean v){ui.post(()->{if(Arrays.asList("awake","dim","unlock").contains(k)){
      if(k.equals("unlock")&&v&&!getSystemService(KeyguardManager.class).isDeviceSecure()){note("Gerätesperre einrichten");web.evaluateJavascript("store('unlock',false);settingsModal()",null);return;}
      prefs.edit().putBoolean(k,v).apply();power();}});}
    @JavascriptInterface public void click(){ui.post(()->web.playSoundEffect(SoundEffectConstants.CLICK));}
    @JavascriptInterface public void feedback(boolean sound){ui.post(()->{web.performHapticFeedback(HapticFeedbackConstants.VIRTUAL_KEY);if(sound)web.playSoundEffect(SoundEffectConstants.CLICK);});}
  }
}
