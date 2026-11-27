import jagex2.client.Client;
import jagex2.config.ObjType;
import jagex2.dash3d.ClientObj;
import jagex2.dash3d.World3D;
import jagex2.datastruct.LinkList;

// ShowObject (rev 245.2)
//
// Calls the reference client's unmodified sortObjStacks (Client.java:8492-8523
// @176a85f) on a real ground pile and prints which obj ends up at the head of
// the list. ObjType.get is served from its 10-slot cache, seeded here in place
// of obj.dat.
//
// Run with -Djava.awt.headless=false: Client is an Applet.
public class ShowObject {
	// each obj: {id, cost, stackable(0/1), count}
	static String top(int[][] objs) {
		ObjType.cache = new ObjType[10];
		for (int i = 0; i < 10; i++) {
			ObjType.cache[i] = new ObjType();
			ObjType.cache[i].id = -1;
		}
		Client c = new Client();
		c.levelTileFlags = new byte[4][104][104];
		c.levelHeightmap = new int[4][105][105];
		c.scene = new World3D(c.levelHeightmap, 104, 104, 4);
		LinkList list = new LinkList();
		for (int i = 0; i < objs.length; i++) {
			ObjType.cache[i].id = objs[i][0];
			ObjType.cache[i].cost = objs[i][1];
			ObjType.cache[i].stackable = objs[i][2] == 1;
			ClientObj o = new ClientObj();
			o.index = objs[i][0];
			o.count = objs[i][3];
			list.push(o);
		}
		c.objStacks[0][50][60] = list;
		try {
			c.sortObjStacks(50, 60);
		} catch (NullPointerException e) {
			return "NPE";
		}
		ClientObj head = (ClientObj) list.head();
		ObjType t = ObjType.get(head.index);
		int v = t.cost;
		if (t.stackable) {
			v *= head.count + 1;
		}
		return "top=" + head.index + " value=" + v;
	}

	public static void main(String[] a) {
		System.out.println("normal " + top(new int[][] { { 1, 10, 1, 100 }, { 2, 500, 0, 1 } }));
		System.out.println("wrap-negative-vs-cheap " + top(new int[][] { { 1, 65000, 1, 33040 }, { 2, 1, 0, 1 } }));
		System.out.println("wrap-negative-alone " + top(new int[][] { { 1, 65000, 1, 33040 } }));
		System.out.println("wrap-g2max " + top(new int[][] { { 1, 40000, 1, 65535 }, { 2, 1, 0, 1 } }));
		System.out.println("wrap-positive " + top(new int[][] { { 1, 131073, 1, 32767 }, { 2, 40000, 0, 1 } }));
		System.out.println("no-wrap-just-below " + top(new int[][] { { 1, 65000, 1, 33037 }, { 2, 1, 0, 1 } }));
	}
}
