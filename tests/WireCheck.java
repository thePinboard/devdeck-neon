package app.devdeck.mobile;
import java.io.*;
import java.util.concurrent.*;
import java.awt.image.BufferedImage;
import javax.imageio.ImageIO;
import okhttp3.*;
import com.google.zxing.*;
import com.google.zxing.common.HybridBinarizer;
import com.google.zxing.qrcode.QRCodeReader;

public class WireCheck {
 public static void main(String[] args)throws Exception{
  BufferedImage im=ImageIO.read(new File(args[0]));int w=im.getWidth(),h=im.getHeight();
  int[] rgb=im.getRGB(0,0,w,h,null,0,w);
  String code=new QRCodeReader().decode(new BinaryBitmap(new HybridBinarizer(new RGBLuminanceSource(w,h,rgb)))).getText();
  String[] fields=Wire.parse(code);
  if(Wire.local("192.168.260.1")||Wire.local("8.8.8.8")||!Wire.local("172.22.1.1"))throw new AssertionError();
  for(boolean good:new boolean[]{false,true}){
   OkHttpClient client=Wire.client(fields[1],good?fields[3]:"0".repeat(64));
   BlockingQueue<String> q=new LinkedBlockingQueue<>();
   WebSocket ws=client.newWebSocket(new Request.Builder().url("wss://"+fields[1]+":8765/v1").build(),new WebSocketListener(){
    public void onOpen(WebSocket s,Response r){s.send("{\"V\":1,\"Pair\":\""+fields[4]+"\",\"Name\":\"JVM\"}");}
    public void onMessage(WebSocket s,String text){q.offer(text);}
    public void onFailure(WebSocket s,Throwable e,Response r){q.offer("failed:"+e.getClass().getName());}
   });
   String first=q.poll(12,TimeUnit.SECONDS);
   if(first==null)throw new AssertionError("handshake timeout");
   if(good){
    if(!first.contains("\"Type\":\"hello\"")||!q.poll(6,TimeUnit.SECONDS).contains("\"Type\":\"layout\"")||!q.poll(6,TimeUnit.SECONDS).contains("\"Type\":\"state\""))throw new AssertionError(first.substring(0,Math.min(18,first.length())));
    System.out.println("PASS: QR read by ZXing + Android Wire + pinned OkHttp + WSS layout and state");
   }else if(!first.startsWith("failed:javax.net.ssl"))throw new AssertionError("pin");
   else System.out.println("PASS: TLS pin rejection");
   ws.cancel();client.dispatcher().executorService().shutdownNow();client.connectionPool().evictAll();
  }
 }
}
