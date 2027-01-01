package app.devdeck.mobile;

import android.app.*;
import android.content.*;
import android.graphics.*;
import android.hardware.camera2.*;
import android.media.*;
import android.os.*;
import android.util.Size;
import android.view.*;
import android.widget.*;
import com.google.zxing.*;
import com.google.zxing.common.*;
import com.google.zxing.qrcode.QRCodeReader;
import java.nio.*;
import java.util.*;
import java.util.concurrent.atomic.AtomicBoolean;

public final class Scan extends Activity implements TextureView.SurfaceTextureListener {
  HandlerThread worker;
  Handler h;
  CameraDevice device;
  ImageReader reader;
  CameraCaptureSession session;
  TextureView view;
  Surface preview;
  volatile boolean paused = true;
  final AtomicBoolean done = new AtomicBoolean();

  protected void onCreate(Bundle b) {
    super.onCreate(b);
    getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
    LinearLayout l = new LinearLayout(this);
    l.setOrientation(LinearLayout.VERTICAL);
    l.setBackgroundColor(0xff09070f);
    int dp=(int)Math.ceil(getResources().getDisplayMetrics().density);
    l.setPadding(12*dp, 30*dp, 12*dp, 22*dp);
    TextView t = new TextView(this);
    t.setText(getIntent().getStringExtra("title"));
    t.setBackgroundColor(0xff09070f);
    t.setTextColor(0xff83ff69);
    t.setTypeface(Typeface.MONOSPACE, Typeface.BOLD);
    t.setTextSize(17);
    t.setPadding(10, 22, 10, 22);
    l.addView(t);
    view = new TextureView(this);
    view.setSurfaceTextureListener(this);
    l.addView(view, new LinearLayout.LayoutParams(-1, 0, 1));
    Button back = new Button(this);
    back.setText(getIntent().getStringExtra("back"));
    back.setTextColor(Color.WHITE);
    back.setBackgroundTintList(android.content.res.ColorStateList.valueOf(0xff5824b2));
    back.setOnClickListener(v -> finish());
    l.addView(back);
    setContentView(l);
  }

  protected void onResume() {
    super.onResume();
    paused = false;
    worker = new HandlerThread("QR");
    worker.start();
    h = new Handler(worker.getLooper());
    if (view.isAvailable()) start();
  }

  protected void onPause() {
    paused = true;
    if (session != null) session.close();
    if (device != null) device.close();
    if (reader != null) reader.close();
    if (preview != null) preview.release();
    session = null;
    device = null;
    reader = null;
    preview = null;
    worker.quitSafely();
    super.onPause();
  }

  void fail() {
    runOnUiThread(
        () -> {
          if (!paused) {
            Toast.makeText(
                    this, "DevDeck · Camera", Toast.LENGTH_LONG)
                .show();
            finish();
          }
        });
  }

  void start() {
    if (paused || reader != null || !view.isAvailable()) return;
    final Handler owner=h;
    try {
      CameraManager manager = getSystemService(CameraManager.class);
      String id = null;
      for (String candidate : manager.getCameraIdList())
        if (Objects.equals(
            manager.getCameraCharacteristics(candidate).get(CameraCharacteristics.LENS_FACING),
            CameraCharacteristics.LENS_FACING_BACK)) {
          id = candidate;
          break;
        }
      if (id == null && manager.getCameraIdList().length > 0) id=manager.getCameraIdList()[0];
      if (id == null) {
        fail();
        return;
      }
      CameraCharacteristics info = manager.getCameraCharacteristics(id);
      Size[] sizes =
          info.get(CameraCharacteristics.SCALER_STREAM_CONFIGURATION_MAP)
              .getOutputSizes(ImageFormat.YUV_420_888);
      Size best = sizes[0];
      for (Size x : sizes)
        if (Math.abs(x.getWidth() - 1280) < Math.abs(best.getWidth() - 1280)) best = x;
      SurfaceTexture surface = view.getSurfaceTexture();
      surface.setDefaultBufferSize(best.getWidth(), best.getHeight());
      preview = new Surface(surface);
      reader =
          ImageReader.newInstance(best.getWidth(), best.getHeight(), ImageFormat.YUV_420_888, 3);
      reader.setOnImageAvailableListener(this::decode, h);
      manager.openCamera(
          id,
          new CameraDevice.StateCallback() {
            public void onOpened(CameraDevice d) {
              if (paused || h!=owner) {
                d.close();
                return;
              }
              device = d;
              try {
                CaptureRequest.Builder b = d.createCaptureRequest(CameraDevice.TEMPLATE_PREVIEW);
                b.addTarget(preview);
                b.addTarget(reader.getSurface());
                int[] modes=info.get(CameraCharacteristics.CONTROL_AF_AVAILABLE_MODES);
                if(modes!=null)for(int mode:modes)if(mode==CaptureRequest.CONTROL_AF_MODE_CONTINUOUS_PICTURE){
                   b.set(CaptureRequest.CONTROL_AF_MODE, mode);break;
                }
                d.createCaptureSession(
                    Arrays.asList(preview, reader.getSurface()),
                    new CameraCaptureSession.StateCallback() {
                      public void onConfigured(CameraCaptureSession s) {
                        if (paused || h!=owner) {
                          s.close();
                          return;
                        }
                        session = s;
                        try {
                          s.setRepeatingRequest(b.build(), null, h);
                        } catch (Exception e) {
                          fail();
                        }
                      }

                      public void onConfigureFailed(CameraCaptureSession s) {
                        fail();
                      }
                    },
                    null);
              } catch (Exception e) {
                fail();
              }
            }

            public void onDisconnected(CameraDevice d) {
              d.close();
              fail();
            }

            public void onError(CameraDevice d, int n) {
              d.close();
              fail();
            }
          },
          null);
    } catch (Exception e) {
      fail();
    }
  }

  long last;

  void decode(ImageReader ir) {
    try (Image im = ir.acquireLatestImage()) {
      if (im == null || paused || ir!=reader || done.get() || SystemClock.elapsedRealtime() - last < 180) return;
      last = SystemClock.elapsedRealtime();
      Image.Plane y = im.getPlanes()[0];
      int w = im.getWidth(), height = im.getHeight();
      ByteBuffer buf = y.getBuffer();
      byte[] data = new byte[w * height];
      for (int i = 0; i < height; i++) {
        buf.position(i * y.getRowStride());
        buf.get(data, i * w, w);
      }
      PlanarYUVLuminanceSource src =
          new PlanarYUVLuminanceSource(data, w, height, 0, 0, w, height, false);
      String v = new QRCodeReader().decode(new BinaryBitmap(new HybridBinarizer(src))).getText();
      if (!v.startsWith("DD1|")
          || v.length() > 250
          || !done.compareAndSet(false, true)) return;
      runOnUiThread(
          () -> {
            setResult(RESULT_OK, new Intent().putExtra("value", v));
            finish();
          });
    } catch (Exception ignored) {
    }
  }

  public void onSurfaceTextureAvailable(SurfaceTexture t, int w, int h) {
    start();
  }

  public boolean onSurfaceTextureDestroyed(SurfaceTexture t) {
    return true;
  }

  public void onSurfaceTextureUpdated(SurfaceTexture t) {}

  public void onSurfaceTextureSizeChanged(SurfaceTexture t, int w, int h) {}
}
