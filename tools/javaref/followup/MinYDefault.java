import jagex2.dash3d.*;

// MinYDefault — ModelSource.minY of a Model fresh out of each constructor and
// after set (ModelSource.java:13 @6834c72: `public int minY = 1000`).
public class MinYDefault {
	public static void main(String[] a) {
		Model.init(1, null);
		Model.unpack(null, 0); // an empty model: no points, no faces
		Model e = new Model((byte) 91);
		System.out.println("Model() " + e.minY);
		System.out.println("Model(int) " + new Model((byte) 4, 0).minY);
		Model merged = new Model(new Model[0], 0, -33019);
		System.out.println("Model(int,Model[]) " + merged.minY);
		merged.pointX = merged.pointY = merged.pointZ = new int[0];
		System.out.println("Model(boolean,boolean,Model,boolean) " + new Model(merged, true, true, 0, true).minY);
		merged.minY = 77;
		System.out.println("Model(boolean,boolean,Model,boolean) of a model with minY 77: " + new Model(merged, true, true, 0, true).minY);
		System.out.println("Model(boolean,Model,boolean) of a model with minY 77: " + new Model(false, 0, merged, false).minY);
		System.out.println("Model(boolean,Model[],int) " + new Model(true, 0, new Model[] { merged, merged }, 2).minY);
		e.set(true, merged);
		System.out.println("set() " + e.minY);
		e.minY = 55;
		e.set(true, merged);
		System.out.println("set() on a model with minY 55: " + e.minY);
	}
}
