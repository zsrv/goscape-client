import jagex2.client.sign.SignLink;
import com.sun.net.httpserver.HttpServer;
import java.net.*;
import java.util.concurrent.atomic.AtomicInteger;

// Does the reference SignLink.reporterror reach any HTTP server when the client runs standalone?
public class ReportError {
	public static void main(String[] a) throws Exception {
		AtomicInteger hits = new AtomicInteger();
		HttpServer srv = HttpServer.create(new InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0);
		srv.createContext("/", ex -> { hits.incrementAndGet(); System.out.println("server got " + ex.getRequestURI()); ex.sendResponseHeaders(200, -1); ex.close(); });
		srv.start();
		System.out.println("mainapp=" + SignLink.mainapp);
		SignLink.startpriv(InetAddress.getLoopbackAddress());
		System.out.println("active=" + SignLink.active + " reporterror=" + SignLink.reporterror);
		SignLink.errorname = "tester";
		long t0 = System.currentTimeMillis();
		SignLink.reporterror("T2 - 1,2,3 - x:y@z&w#v");
		System.out.println("reporterror returned after " + (System.currentTimeMillis() - t0) + " ms, urlstream=" + SignLink.urlstream + ", http requests seen=" + hits.get());
		try {
			SignLink.openurl("crc123");
			System.out.println("openurl ok");
		} catch (java.io.IOException e) {
			System.out.println("openurl threw: " + e.getMessage());
		}
		srv.stop(0);
		System.exit(0);
	}
}
