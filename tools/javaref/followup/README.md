# javaref/followup — Java reference harnesses of the audit follow-ups

Small Java programs that run the **unmodified** reference client classes
(LostCityRS/Client-Java, branch `225-clean`, commit `cc3781d`), or a method
body lifted verbatim where the method cannot be called on its own, and print
what they compute. The Go tests named in the table take their expected values
from this output.

Compile the reference sources once, then a harness against them:

    javac -nowarn -d <classes> $(find <Client-Java>/src/main/java -name '*.java')
    javac -nowarn -cp <classes> -d <classes> tools/javaref/followup/<Name>.java
    java -cp <classes> <Name> [arguments]

`CertDesc` must be run with `-Dfile.encoding=ISO-8859-1`: the reference turns
strings into bytes with the platform charset, and the port assumes the
client's was Latin-1. `ReportError` starts the signlink thread, which creates
`.file_store_32` in the first candidate directory it can write to — run it
from a scratch directory.

| harness | reference code run | Go test / fixture |
|---|---|---|
| `ReportError` | `signlink.reporterror` beside a counting HTTP server | `signlink.TestReportErrorSendsNothing` |
| `EmptyOps <config archive>` | `ObjType` / `LocType` / `NpcType` decoders: non-null empty `op` / `iop` entries in the cache | (count only: none) |
| `JagHash` | `Jagfile.read`'s name hash, lifted, then `Jagfile.read` itself | `io.TestJagFileReadNameHash` |
| `FloatTables` | the brightness jitter (`Pix3D.java:255`), draws where a fused multiply-subtract would differ | `pix3d.TestJitterBrightness` |
| `ColourTable` | `Pix3D.setBrightness`'s loop and `setGamma`, lifted without the random jitter | `pix3d.TestColourTableJavaRef` |
| `ProjRun <flights> [full]` | `ProjectileEntity` constructor, `updateVelocity`, `update`; `Math.tan` of the 256 launch angles | `entity.TestProjectileEntityJavaRef`, `entity/testdata/javaref_proj.txt` (`ProjRun 60`) |
| `StructRun <ops>` | `LinkList`, `DoublyLinkList`, `HashTable`, `LruCache` | `datastruct.TestStructJavaRef`, `hashtable.TestHashTableJavaRef`, `datastruct/testdata/javaref_struct.txt` (`StructRun 3000`) |
| `BlendRun` | `Pix32.copyPixelsAlpha`, `PixFont.drawMaskAlpha` on single pixels; `WordFilter.firstFragmentId` | `pix32.TestTransPlotJavaRef` (`testdata/javaref_alpha.txt`: the `alpha` lines), `pixfont.TestDrawMaskAlphaJavaRef` (`testdata/javaref_mask.txt`: the `mask` lines), `wordfilter.TestFirstFragmentIDJavaRef` |
| `EntityRun <rounds>` | `PathingEntity.teleport` / `moveAlongRoute`, `PlayerEntity.read` (fields, name, appearance hash), `SpotAnimEntity` constructor and `update`, the `LocEntity` (non-random branch) and `LocMergeEntity` constructors; `client.field1307` / `field1438` | `playerentity.TestEntityJavaRef`, `playerentity/testdata/javaref_entity.txt` (`EntityRun 25`) |
| `CertDesc` | `ObjType.get` / `toCertificate` for a linked name outside ASCII | `objtype.TestToCertificateDescIsOneBytePerChar` |

Not carried over from rev-274's directory, because the code they run does not
exist at this revision or belongs to the client class: `TempModelFlag`,
`OdCadence`, `NullStrings`, `MouseFlush`, `CamShake`, `callargs.py`.
