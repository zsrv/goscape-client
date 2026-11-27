import jagex2.dash3d.*;

// MinYDefault — ModelSource.minY of a Model fresh out of each constructor
// (ModelSource.java:12 @01f1608: `public int minY = 1000`).
public class MinYDefault {
	public static void main(String[] a) {
		Model e = new Model();
		System.out.println("Model() " + e.minY);
		Model merged = new Model(0, new Model[0]);
		System.out.println("Model(int,Model[]) " + merged.minY);
		merged.vertexX = merged.vertexY = merged.vertexZ = new int[0];
		System.out.println("Model(Model,boolean,boolean,boolean) " + new Model(merged, true, true, true).minY);
		merged.minY = 77;
		System.out.println("Model(Model,boolean,boolean,boolean) of a model with minY 77: " + new Model(merged, true, true, true).minY);
		System.out.println("Model(boolean,boolean,Model) of a model with minY 77: " + new Model(false, false, merged).minY);
		System.out.println("Model(boolean,int,Model[]) " + new Model(true, 0, new Model[0]).minY);
		e.set(true, merged);
		System.out.println("set() " + e.minY);
		e.minY = 55;
		e.set(true, merged);
		System.out.println("set() on a model with minY 55: " + e.minY);
	}
}
