import jagex2.dash3d.*;

// MinYDefault — ModelSource.minY of a Model fresh out of each constructor
// (ModelSource.java:13 @176a85f: `public int minY = 1000`).
public class MinYDefault {
	public static void main(String[] a) {
		Model e = new Model();
		System.out.println("Model() " + e.minY);
		Model merged = new Model(new Model[0], 0);
		System.out.println("Model(Model[],int) " + merged.minY);
		merged.vertexX = merged.vertexY = merged.vertexZ = new int[0];
		System.out.println("Model(boolean,Model,boolean,boolean) " + new Model(true, merged, true, true).minY);
		merged.minY = 77;
		System.out.println("Model(boolean,Model,boolean,boolean) of a model with minY 77: " + new Model(true, merged, true, true).minY);
		System.out.println("Model(boolean,boolean,Model) of a model with minY 77: " + new Model(false, false, merged).minY);
		System.out.println("Model(int,boolean,Model[]) " + new Model(0, true, new Model[0]).minY);
		e.set(merged, true);
		System.out.println("set() " + e.minY);
		e.minY = 55;
		e.set(merged, true);
		System.out.println("set() on a model with minY 55: " + e.minY);
	}
}
