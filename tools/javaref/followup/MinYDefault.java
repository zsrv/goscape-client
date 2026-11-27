import jagex2.dash3d.*;

// MinYDefault — ModelSource.minY of a Model fresh out of each constructor
// (ModelSource.java:13 @2e62978: `public int minY = 1000`).
public class MinYDefault {
	public static void main(String[] a) {
		Model e = new Model();
		System.out.println("Model() " + e.minY);
		Model merged = new Model(new Model[0], 0);
		System.out.println("Model(Model[],int) " + merged.minY);
		merged.vertexX = merged.vertexY = merged.vertexZ = new int[0];
		System.out.println("Model(boolean,boolean,boolean,Model) " + new Model(true, true, true, merged).minY);
		merged.minY = 77;
		System.out.println("Model(boolean,boolean,boolean,Model) of a model with minY 77: " + new Model(true, true, true, merged).minY);
		System.out.println("Model(boolean,Model,boolean) of a model with minY 77: " + new Model(false, merged, false).minY);
		System.out.println("Model(int,Model[],boolean) " + new Model(0, new Model[0], true).minY);
		e.set(true, merged);
		System.out.println("set() " + e.minY);
		e.minY = 55;
		e.set(true, merged);
		System.out.println("set() on a model with minY 55: " + e.minY);
	}
}
