import jagex2.dash3d.*;

// MinYDefault — ModelSource.minY of a Model fresh out of each constructor and
// after set (ModelSource.java:13 @32f3062: `public int minY = 1000`).
public class MinYDefault {
	public static void main(String[] a) {
		Model.init(1, null);
		Model.unpack(0, null); // an empty model: no points, no faces
		Model e = new Model();
		System.out.println("Model() " + e.minY);
		System.out.println("Model(int) " + new Model(0).minY);
		Model merged = new Model(0, new Model[0]);
		System.out.println("Model(int,Model[]) " + merged.minY);
		merged.pointX = merged.pointY = merged.pointZ = new int[0];
		System.out.println("Model(boolean,boolean,Model,boolean) " + new Model(true, true, merged, true).minY);
		merged.minY = 77;
		System.out.println("Model(boolean,boolean,Model,boolean) of a model with minY 77: " + new Model(true, true, merged, true).minY);
		System.out.println("Model(boolean,Model,boolean) of a model with minY 77: " + new Model(false, merged, false).minY);
		System.out.println("Model(boolean,Model[],int) " + new Model(true, new Model[0], 0).minY);
		e.set(merged, true);
		System.out.println("set() " + e.minY);
		e.minY = 55;
		e.set(merged, true);
		System.out.println("set() on a model with minY 55: " + e.minY);
	}
}
