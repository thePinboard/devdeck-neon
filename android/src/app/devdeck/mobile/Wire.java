package app.devdeck.mobile;
import java.security.*;
import java.security.cert.X509Certificate;
import java.security.cert.CertificateException;
import java.net.*;
import java.util.concurrent.TimeUnit;
import javax.net.ssl.*;
import okhttp3.*;

final class Wire {
  static boolean local(String s){
    if(!s.matches("[0-9]{1,3}(\\.[0-9]{1,3}){3}"))return false;
    String[] a=s.split("\\.");for(String b:a)if((b.length()>1&&b.startsWith("0"))||Integer.parseInt(b)>255)return false;
    int x=Integer.parseInt(a[0]),y=Integer.parseInt(a[1]);
    return x==10||x==172&&y>=16&&y<=31||x==192&&y==168||s.equals("127.0.0.1");
  }
  static String[] parse(String raw)throws Exception{
    String[] p=raw.trim().split("\\|",-1);
    if(p.length!=5||!p[0].equals("DD1")||!local(p[1])||!p[2].equals("8765")||!p[3].matches("[a-f0-9]{64}")||!p[4].matches("[a-zA-Z0-9_-]{32}"))throw new IllegalArgumentException();
    return p;
  }
  static String fingerprint(X509Certificate c)throws Exception {
    byte[] bytes=MessageDigest.getInstance("SHA-256").digest(c.getEncoded());
    StringBuilder s=new StringBuilder();for(byte b:bytes)s.append(Integer.toHexString((b&255)|256).substring(1));return s.toString();
  }
  static OkHttpClient client(String ip,String pin)throws Exception{
    if(!local(ip)||!pin.matches("[a-f0-9]{64}"))throw new IllegalArgumentException();
    X509TrustManager tm=new X509TrustManager(){
      public X509Certificate[] getAcceptedIssuers(){return new X509Certificate[0];}
      public void checkClientTrusted(X509Certificate[] c,String a)throws CertificateException{throw new CertificateException();}
      public void checkServerTrusted(X509Certificate[] c,String a)throws CertificateException{
        try{if(c==null||c.length!=1||!pin.equals(fingerprint(c[0])))throw new CertificateException("Pin");c[0].checkValidity();}
        catch(Exception e){throw new CertificateException(e);}
      }
    };
    SSLContext tls=SSLContext.getInstance("TLS");tls.init(null,new TrustManager[]{tm},null);
    return new OkHttpClient.Builder().proxy(Proxy.NO_PROXY).sslSocketFactory(tls.getSocketFactory(),tm)
      .hostnameVerifier((name,s)->{try{return ip.equals(name)&&pin.equals(fingerprint((X509Certificate)s.getPeerCertificates()[0]));}catch(Exception e){return false;}})
      .retryOnConnectionFailure(false).followRedirects(false).followSslRedirects(false)
      .connectTimeout(5,TimeUnit.SECONDS).pingInterval(5,TimeUnit.SECONDS).writeTimeout(3,TimeUnit.SECONDS).build();
  }
  static void wake(String mac)throws Exception{
    String[] parts=mac.split(":");if(parts.length!=6)throw new IllegalArgumentException();
    byte[] data=new byte[102];for(int i=0;i<6;i++)data[i]=(byte)255;
    for(int i=6;i<102;i++)data[i]=(byte)Integer.parseInt(parts[i%6],16);
    try(DatagramSocket socket=new DatagramSocket()){
      socket.setBroadcast(true);DatagramPacket packet=new DatagramPacket(data,102,InetAddress.getByName("255.255.255.255"),9);
      for(int i=0;i<3;i++){socket.send(packet);Thread.sleep(100);}
    }
  }
}
