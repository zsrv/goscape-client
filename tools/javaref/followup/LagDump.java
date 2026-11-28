import jagex2.client.Client;
import jagex2.client.GameShell;
import jagex2.io.ClientStream;
import jagex2.io.Isaac;
import jagex2.io.OnDemand;
import jagex2.io.Packet;
import java.io.*;
import java.lang.reflect.Field;
import java.net.InetAddress;
import java.net.ServerSocket;
import java.net.Socket;

// LagDump
//
// The "::lag" console dump of the unmodified client, section by section.
// Every section prints a "# ..." heading and then, between "[" and "]" lines,
// exactly what the reference code wrote to System.out.
//
//  lag-bare / lag-full   Client.lag (Client.java:4831-4845 @01f1608) on a
//                        Client allocated without its constructor: first with
//                        no OnDemand and no stream, then with both. The line
//                        after "]" is GameShell.debug as lag left it.
//  stream-*              ClientStream.debug (ClientStream.java:191-201) on a
//                        stream over a loopback socket: fresh, after a write
//                        the writer thread has sent, with ioerror set, closed.
//  cmd-staff / cmd-user  Client.handleInputKey (Client.java:4584-4828) with
//                        "::lag" typed and Enter in the key queue, for
//                        staffmodlevel 2 and 0: what it printed, then the
//                        bytes it put in the out packet (ISAAC keyed with
//                        zeros) and the chat line left behind.
//  od-cycle              OnDemand.cycle, the "Od-cycle" figure, around the
//                        worker thread's passes (OnDemand.run,
//                        OnDemand.java:414-515): the counter goes up at the
//                        top of the loop, before the sleep, so it reads one
//                        more than the passes done. A pass that finds nothing
//                        pending clears `message` (489-490): the harness sets
//                        it and waits for that to count the passes.
//  draw-cycle            Client.draw (Client.java:2002-2017): drawCycle is
//                        counted after the error screens are ruled out and
//                        before anything is drawn. Neither screen can be drawn
//                        here (there is no window), so both calls end in an
//                        exception; the counter shows how far each got.
//  shell                 GameShell.run (GameShell.java:134-251) driven by a
//                        subclass that only counts, and takes 23 ms to draw
//                        (longer than the 20 ms frame, so that the ten pass
//                        times differ): the twelfth draw sets `debug`,
//                        the thirteenth ends the loop. The timings
//                        are those of this run; the Go test feeds the same
//                        numbers to its own dump and compares the text.
public class LagDump {
	static sun.misc.Unsafe u;
	static final PrintStream std = System.out;

	interface Body { void run() throws Exception; }

	static void section(String name, Body b) throws Exception {
		ByteArrayOutputStream printed = new ByteArrayOutputStream();
		System.setOut(new PrintStream(printed, true));
		try {
			b.run();
		} finally {
			System.setOut(std);
		}
		std.println("# " + name);
		std.println("[");
		std.print(printed.toString());
		std.println("]");
	}

	static void put(Object o, Class<?> k, String field, Object v) throws Exception {
		u.putObject(o, u.objectFieldOffset(k.getDeclaredField(field)), v);
	}

	// Shell runs GameShell.run() without a window.
	static class Shell extends GameShell {
		int loops, draws;
		java.awt.Canvas canvas;
		public java.awt.Component getBaseComponent() { return canvas; }
		public void drawProgress(int p, String s) { }
		public void load() { }
		public void update() { loops++; }
		public void unload() { }
		public void draw() {
			draws++;
			try { Thread.sleep(23); } catch (InterruptedException e) { }
			if (draws == 12) debug = true;
			if (draws == 13) state = -2; // -1 would call shutdown(), which exits the JVM here
		}
	}

	static Client typing(String line, int staff) throws Exception {
		Client c = (Client) u.allocateInstance(Client.class);
		put(c, GameShell.class, "keyQueue", new int[128]);
		c.keyQueue[0] = 10;
		c.keyQueueWritePos = 1;
		c.viewportInterfaceId = -1;
		c.reportAbuseInterfaceId = -1;
		c.chatInterfaceId = -1;
		c.reportAbuseInput = "";
		c.chatTyped = line;
		c.staffmodlevel = staff;
		c.out = Packet.alloc(1);
		c.out.random = new Isaac(new int[4]);
		c.flameCycle = 31;
		Client.loopCycle = 32;
		Client.drawCycle = 33;
		c.ptype = 34;
		c.psize = 35;
		return c;
	}

	static void sent(Client c) {
		StringBuilder b = new StringBuilder();
		for (int i = 0; i < c.out.pos; i++) b.append(String.format("%02x", c.out.data[i] & 0xFF));
		std.println("out=" + b + " chatInput=[" + c.chatTyped + "] debug=" + c.debug);
	}

	public static void main(String[] a) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		u = (sun.misc.Unsafe) uf.get(null);

		Client bare = (Client) u.allocateInstance(Client.class);
		Client.loopCycle = 0;
		Client.drawCycle = 0;
		section("lag-bare", () -> bare.lag());
		std.println("debug=" + bare.debug);

		Client c = (Client) u.allocateInstance(Client.class);
		c.flameCycle = 1234;
		c.onDemand = (OnDemand) u.allocateInstance(OnDemand.class);
		c.onDemand.cycle = 77;
		Client.loopCycle = 4321;
		Client.drawCycle = 999;
		c.ptype = 184;
		c.psize = -1;
		ServerSocket ss = new ServerSocket(0, 1, InetAddress.getLoopbackAddress());
		Socket near = new Socket(InetAddress.getLoopbackAddress(), ss.getLocalPort());
		Socket far = ss.accept();
		c.stream = new ClientStream(near, c);
		far.getOutputStream().write(new byte[7]);
		far.getOutputStream().flush();
		while (c.stream.available() != 7) Thread.sleep(2);
		final Client full = c;
		section("lag-full", () -> full.lag());
		std.println("debug=" + full.debug);

		final ClientStream s = c.stream;
		section("stream-fresh", () -> s.debug());
		s.write(5, 0, new byte[] { 1, 2, 3, 4, 5 });
		far.getInputStream().readNBytes(5);
		while (s.tcycl != s.tnum) Thread.sleep(2);
		section("stream-written", () -> s.debug());
		s.ioerror = true;
		section("stream-ioerror", () -> s.debug());
		s.close();
		section("stream-closed", () -> s.debug());
		far.close();
		ss.close();

		final Client staff = typing("::lag", 2);
		section("cmd-staff", () -> staff.handleInputKey());
		sent(staff);
		final Client user = typing("::lag", 0);
		section("cmd-user", () -> user.handleInputKey());
		sent(user);

		std.println("# od-cycle");
		OnDemand od = new OnDemand();
		od.app = (Client) u.allocateInstance(Client.class);
		put(od.app, Client.class, "fileStreams", new jagex2.io.FileStream[5]);
		od.message = "x";
		std.println("not started: cycle=" + od.cycle);
		Thread worker = new Thread(od);
		worker.start();
		Thread.sleep(8);
		std.println("asleep before pass 1: cycle=" + od.cycle + " passes=" + (od.message.equals("x") ? 0 : 1));
		for (int pass = 1; pass <= 3; pass++) {
			while (od.message.equals("x")) Thread.sleep(1);
			Thread.sleep(6);
			std.println("asleep after pass " + pass + ": cycle=" + od.cycle);
			od.message = "x";
		}
		od.stop();
		worker.join();
		std.println("stopped: cycle=" + od.cycle);

		std.println("# draw-cycle");
		Client.drawCycle = 0;
		Client dc = (Client) u.allocateInstance(Client.class);
		dc.errorHost = true;
		try { dc.draw(); } catch (Throwable e) { }
		std.println("error screen: drawCycle=" + Client.drawCycle);
		dc.errorHost = false;
		try { dc.draw(); } catch (Throwable e) { }
		std.println("title screen: drawCycle=" + Client.drawCycle);

		final Shell sh = (Shell) u.allocateInstance(Shell.class);
		put(sh, GameShell.class, "otim", new long[10]);
		sh.canvas = new java.awt.Canvas();
		sh.deltime = 20;
		sh.mindel = 1;
		section("shell", () -> sh.run());
		std.println("loops=" + sh.loops + " draws=" + sh.draws + " debug=" + sh.debug + " state=" + sh.state);
	}
}
