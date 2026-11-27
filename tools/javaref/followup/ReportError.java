import sign.signlink;
import com.sun.net.httpserver.HttpServer;
import java.net.*;
import java.util.concurrent.atomic.AtomicInteger;

// Does the reference signlink.reporterror reach any HTTP server when the client runs standalone?
public class ReportError {
	public static void main(String[] a) throws Exception {
		AtomicInteger hits = new AtomicInteger();
		HttpServer srv = HttpServer.create(new InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0);
		srv.createContext("/", ex -> { hits.incrementAndGet(); System.out.println("server got " + ex.getRequestURI()); ex.sendResponseHeaders(200, -1); ex.close(); });
		srv.start();
		System.out.println("mainapp=" + signlink.mainapp);
		signlink.startpriv(InetAddress.getLoopbackAddress());
		System.out.println("active=" + signlink.active + " reporterror=" + signlink.reporterror);
		signlink.errorname = "tester";
		long t0 = System.currentTimeMillis();
		signlink.reporterror("T2 - 1,2,3 - x:y@z&w#v");
		System.out.println("reporterror returned after " + (System.currentTimeMillis() - t0) + " ms, urlstream=" + signlink.urlstream + ", http requests seen=" + hits.get());
		try {
			signlink.openurl("crc123");
			System.out.println("openurl ok");
		} catch (java.io.IOException e) {
			System.out.println("openurl threw: " + e.getMessage());
		}
		srv.stop(0);
		System.exit(0);
	}
}
