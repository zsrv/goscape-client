import jagex2.client.Client;
import jagex2.client.GameShell;
import jagex2.io.*;
import java.io.*;
import java.lang.reflect.Field;
import java.net.*;

// OdCadence <cache dir> cache|nocache <seconds>
//
// Runs the reference OnDemand worker thread (OnDemand.run, OnDemand.java:380-461
// @32f3062) against a local server that completes the handshake and then never
// answers, with one urgent request that is not in the (empty) local cache.
// Prints when the server saw each request frame and when the connection was
// closed, and the worker's pass counter once a second. "cache" gives the client
// a non-null fileStreams[0] (the 50 ms sleep while topPriority == 0), "nocache"
// leaves it null (the 20 ms sleep).
public class OdCadence {
	static long t0;
	static synchronized void log(String s) { System.out.println((System.currentTimeMillis() - t0) + " ms: " + s); }

	public static void main(String[] a) throws Exception {
		String cache = a[0];
		boolean withCache = a[1].equals("cache");
		int seconds = Integer.parseInt(a[2]);

		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		sun.misc.Unsafe u = (sun.misc.Unsafe) uf.get(null);
		Client app = (Client) u.allocateInstance(Client.class);
		Field frame = GameShell.class.getDeclaredField("frame");
		frame.setAccessible(true);
		frame.set(app, u.allocateInstance(frame.getType())); // getCodeBase() -> http://127.0.0.1:(portOff+80)
		FileStream[] streams = new FileStream[5];
		Field fs = Client.class.getDeclaredField("fileStreams");
		fs.setAccessible(true);
		fs.set(app, streams);

		// versionlist from the real cache; request files from an empty one.
		RandomAccessFile dat = new RandomAccessFile(cache + "/main_file_cache.dat", "r");
		FileStream real0 = new FileStream(dat, 500000, new RandomAccessFile(cache + "/main_file_cache.idx0", "r"), 1, (byte) 4);
		JagFile versionlist = new JagFile(real0.readFromFile(5), 0);
		File dir = java.nio.file.Files.createTempDirectory("odcadence").toFile();
		RandomAccessFile edat = new RandomAccessFile(new File(dir, "dat"), "rw");
		for (int i = 0; i < 5; i++) {
			FileStream s = new FileStream(edat, 500000, new RandomAccessFile(new File(dir, "idx" + i), "rw"), i + 1, (byte) 4);
			if (i > 0 || withCache) streams[i] = s;
		}

		// The port must be >= 43594: getCodeBase() builds "http://127.0.0.1:" + (portOff + 80).
		ServerSocket bound = null;
		for (int p = 50000 + (int) (System.nanoTime() % 5000); bound == null; p++) {
			try { bound = new ServerSocket(p, 5, InetAddress.getByName("127.0.0.1")); } catch (IOException e) { }
		}
		ServerSocket ss = bound;
		Client.portOffset = ss.getLocalPort() - 43594;
		Thread srv = new Thread(() -> {
			try {
				while (true) {
					Socket c = ss.accept();
					log("server: accepted");
					InputStream in = c.getInputStream();
					in.read();
					c.getOutputStream().write(new byte[8]);
					byte[] f = new byte[4];
					while (true) {
						int n = 0;
						while (n < 4) { int r = in.read(f, n, 4 - n); if (r < 0) { n = -1; break; } n += r; }
						if (n < 0) { log("server: connection closed by client"); break; }
						log("server: frame " + f[0] + "," + (((f[1] & 0xFF) << 8) + (f[2] & 0xFF)) + "," + f[3]);
					}
				}
			} catch (IOException e) { }
		});
		srv.setDaemon(true);
		srv.start();

		t0 = System.currentTimeMillis();
		OnDemand od = new OnDemand();
		od.init(versionlist, app);
		log("topPriority=" + od.topPriority + " fileStreams[0]=" + (app.fileStreams[0] != null));
		od.request(0, 1);
		log("requested 0,1 remaining=" + od.remaining());
		int last = od.field845;
		for (int s = 1; s <= seconds; s++) {
			Thread.sleep(1000);
			int c = od.field845;
			if (s <= 5 || s % 10 == 0) log("passes in the last second: " + (c - last) + " (cycle " + c + ", packetCycle " + od.field842 + ")");
			last = c;
		}
		od.stop();
		for (File f : dir.listFiles()) f.delete();
		dir.delete();
		System.exit(0);
	}
}
