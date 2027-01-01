package app.devdeck.mobile;
import static org.junit.Assert.*;
import android.os.Build;
import android.view.*;
import android.webkit.*;
import org.junit.*;
import org.junit.runner.RunWith;
import org.robolectric.*;
import org.robolectric.android.controller.ActivityController;
import org.robolectric.annotation.*;

@RunWith(RobolectricTestRunner.class)
@Config(sdk={26,29,34,37},qualifiers="de-rDE-w411dp-h891dp-xxhdpi")
public class AndroidTest {
 @Test public void startup()throws Exception{
   try(ActivityController<Main> c=Robolectric.buildActivity(Main.class).setup()){
    Main m=c.get();assertNotNull(m.web);
    assertTrue(m.web.getSettings().getJavaScriptEnabled());
    assertFalse(m.web.getSettings().getAllowFileAccess());
    assertFalse(m.web.getSettings().getAllowContentAccess());
    assertEquals("https://devdeck.invalid/index.html",m.web.getUrl());
    assertNotNull(m.getAssets().open("deck.js"));
    assertTrue((m.getWindow().getAttributes().flags&WindowManager.LayoutParams.FLAG_SECURE)!=0);
    if(Build.VERSION.SDK_INT<37)assertTrue(m.permitted());
    assertTrue(m.verified);assertNull(m.socket);
    c.pause().stop();assertFalse(m.running);assertNull(m.socket);
    c.restart().start().resume().visible();assertTrue(m.running);
   }
 }
 @Test public void invalidQr()throws Exception{
  String[] bad={"","DD1|host|8765|00|00","https://example.com","DD1|127.0.0.1|8764|00|a","DD1|192.168.01.4|8765|0|a"};
  for(String raw:bad)try{Wire.parse(raw);fail("Unexpected QR");}catch(IllegalArgumentException good){}
  assertTrue(Wire.local("192.168.8.169"));assertFalse(Wire.local("169.254.1.1"));assertFalse(Wire.local("127.0.0.2"));
 }
 @Test @Config(qualifiers="de-rDE-w1280dp-h800dp-land-xhdpi")
 public void tablet(){
  try(ActivityController<Main> c=Robolectric.buildActivity(Main.class).setup()){
   Main m=c.get();assertNotNull(m.web);
   m.brightness(.08f);assertEquals(.08f,m.getWindow().getAttributes().screenBrightness,.01);
   m.dimmed=true;m.onUserInteraction();assertEquals(-1f,m.getWindow().getAttributes().screenBrightness,.01);
  }
 }

 @Test public void resumeAfterQr()throws Exception{
  try(ActivityController<Main> c=Robolectric.buildActivity(Main.class).setup()){
   Main m=c.get();m.loaded=true;
   if(Build.VERSION.SDK_INT>=37) Shadows.shadowOf(m.getApplication()).grantPermissions(m.LAN);
   assertTrue(m.permitted());
   m.asking=true;
   c.pause().stop();
   String qr="DD1|127.0.0.1|8765|"+"a".repeat(64)+"|"+"b".repeat(32);
   m.onActivityResult(3,android.app.Activity.RESULT_OK,new android.content.Intent().putExtra("value",qr));
   assertFalse(m.asking);assertNotNull(m.current);assertNull(m.socket);
   c.restart().start().resume().visible();
   assertTrue(m.running);assertNotNull(m.socket);
   c.pause();assertNull(m.socket);assertNull(m.client);
  }
 }

 @Test public void launcherAndScanWindow()throws Exception{
  android.app.Application context=RuntimeEnvironment.getApplication();
  assertEquals("app.devdeck.mobile.neon",context.getPackageName());
  android.content.pm.PackageManager pm=context.getPackageManager();
  assertEquals(Main.class.getName(),pm.getLaunchIntentForPackage(context.getPackageName()).getComponent().getClassName());
  int launcher=pm.getApplicationInfo(context.getPackageName(),0).icon;
  assertEquals(app.devdeck.mobile.neon.R.mipmap.launcher,launcher);
  assertTrue(context.getResources().getDrawable(launcher,context.getTheme()) instanceof android.graphics.drawable.AdaptiveIconDrawable);
  try(ActivityController<Scan> c=Robolectric.buildActivity(Scan.class).setup()){
   Scan s=c.get();assertNotNull(s.view);assertFalse(s.paused);
   android.os.Handler previous=s.h;
   c.pause().stop();assertTrue(s.paused);assertNull(s.preview);assertNull(s.device);
   c.restart().start().resume().visible();assertFalse(s.paused);assertNotSame(previous,s.h);
  }
 }
}
