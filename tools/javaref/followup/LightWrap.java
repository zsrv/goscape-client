import jagex2.dash3d.Model;
import jagex2.dash3d.VertexNormal;

// LightWrap — Model.applyLighting and Model.mulColourLightness
// (Model.java:1503-1572 @01f1608) on the unmodified class, with vertex normals
// and scalars large enough that the int dot product, the divisor `w *
// attenuation`, their sum with the ambient and the `(hsl & 0x7F) * scalar`
// product wrap. Real models stay far below that; this pins the arithmetic.
//
//   light <x> <y> <z> <w> <ambient> <attenuation> <lx> <ly> <lz> <colour> <info, ~ for none> => <colourA> | EXC:<class>
//   mul <hsl> <scalar> <info> => <result>
public class LightWrap {
	public static void main(String[] a) {
		int[][] cases = {
			// normal x y z w, ambient, attenuation, light x y z, colour, info (-1: no faceInfo array)
			{ 1000, 2000, 3000, 3, 64, 850, -50, -10, -50, 0x1234, -1 },
			{ 77208900, -21429501, 6243643, 1, 64, 1431655766, -50, -10, -50, 0x1234, -1 },
			{ -31822038, 19562214, -14977023, 2, 64, 1431655766, -50, -10, -50, 0x1234, -1 },
			{ 8296896, 11029821, 65294964, 1, 64, 1431655766, -50, -10, -50, 0x5A7F, -1 },
			{ 18391395, -50672497, -59784811, 5, 64, 715827883, -50, -10, -50, 0x0E55, 0 },
			{ -11119693, 1287755, 84400409, 2, 64, 715827883, -50, -10, -50, 0x0E55, 0 },
			{ 53209756, 226967, 74704351, 3, 64, 715827883, -50, -10, -50, 0x0E55, 0 },
			{ 50000000, 0, 0, 1, 64, 1, -50, -10, -50, 3, 2 },
			{ 300, -400, 500, 65536, 64, 65536, -50, -10, -50, 0x1234, -1 },
		};
		for (int[] c : cases) {
			Model m = new Model();
			m.faceCount = 1;
			m.faceVertexA = new int[] { 0 };
			m.faceVertexB = new int[] { 0 };
			m.faceVertexC = new int[] { 0 };
			m.faceColour = new int[] { c[9] };
			m.faceColourA = new int[1];
			m.faceColourB = new int[1];
			m.faceColourC = new int[1];
			if (c[10] != -1) m.faceInfo = new int[] { c[10] };
			VertexNormal n = new VertexNormal();
			n.x = c[0]; n.y = c[1]; n.z = c[2]; n.w = c[3];
			m.vertexNormal = new VertexNormal[] { n };
			String r;
			try {
				m.applyLighting(c[4], c[5], c[6], c[7], c[8]);
				r = Integer.toString(m.faceColourA[0]);
			} catch (ArithmeticException e) {
				r = "EXC:DIV";
			}
			System.out.println("light " + c[0] + " " + c[1] + " " + c[2] + " " + c[3] + " " + c[4] + " " + c[5] + " " + c[6] + " " + c[7] + " " + c[8] + " " + c[9] + " " + (c[10] == -1 ? "~" : Integer.toString(c[10])) + " => " + r);
		}
		int[][] muls = { { 0x1234, 60, 0 }, { 0x5A40, 40000000, 0 }, { 0x5A7F, 33818641, 0 }, { 0x5A40, -33818641, 0 }, { 0x5A40, 1073741884, 0 }, { 0x1234, 1073741884, 0 }, { 0x1234, 2147483647, 0 }, { 7, 40000000, 2 }, { 7, -5, 2 } };
		for (int[] c : muls) System.out.println("mul " + c[0] + " " + c[1] + " " + c[2] + " => " + Model.mulColourLightness(c[0], c[1], c[2]));
	}
}
