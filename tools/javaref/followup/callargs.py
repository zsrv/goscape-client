# callargs.py <java files, comma separated> <go files, comma separated>
#
# Compares the literal arguments of the client's draw-method calls between the
# Java reference (rev-254 names and argument orders) and the Go port: every
# call of a listed method is put into a common role order (x, y, width, ...),
# its literal arguments (numbers, strings, booleans) are kept and the others
# become '?', and the calls of the two sides are compared as multisets. A Java
# call with no Go call carrying the same literals in the same roles is printed
# (J <lines> <roles>), and so is a Go call with no Java call (G ...).
# Non-literal arguments are not compared; role '_' is not compared at all.
import re, sys, collections
J=sys.argv[1].split(','); G=sys.argv[2].split(',')
# java call pattern: (roles in the Java positional order, go call pattern, roles in the Go positional order)
MAP={
 r'\.fillRect\(':(['h','w','x','y','col'],r'\.FillRect\(',['y','x','col','w','h']),
 r'\.fillRectTrans\(':(['y','al','x','h','w','col'],r'\.FillRectTrans\(',['y','al','h','w','col','x']),
 r'\.drawRect\(':(['col','w','y','x','h'],r'\.DrawRect\(',['x','col','h','y','w']),
 r'\.drawRectTrans\(':(['al','col','w','x','h','y'],r'\.DrawRectTrans\(',['h','col','x','y','w','al']),
 r'\.hline\(':(['x','y','col','w'],r'\.HLine\(',['col','y','w','x']),
 r'\.hlineTrans\(':(['col','y','w','al','x'],r'\.HLineTrans\(',['y','w','col','x','al']),
 r'\.vline\(':(['y','h','col','x','_'],r'\.VLine\(',['col','y','h','x']),
 r'\.vlineTrans\(':(['x','al','col','y','h'],r'\.VLineTrans\(',['x','y','al','h','col']),
 r'\.setClipping\(':(['r','l','b','t'],r'\.SetClipping\(',['b','t','r','l']),
 r'\.drawString\(':(['col','x','y','t'],r'\.DrawString\(',['x','y','col','t']),
 r'\.centreString\(':(['y','t','x','col'],r'\.CentreString\(',['y','col','t','x']),
 r'\.drawStringTag\(':(['sh','t','y','col','x'],r'\.DrawStringTaggable\(',['x','y','t','sh','col']),
 r'\.centreStringTag\(':(['col','x','t','y','sh'],r'\.DrawStringTaggableCenter\(',['x','col','sh','y','t']),
 r'\.centreStringWave\(':(['ph','col','x','t','y'],r'\.DrawCenteredWave\(',['ph','x','y','col','t']),
 r'\.drawStringAntiMacro\(':(['y','t','col','sh','sd','x'],r'\.DrawStringTooltip\(',['sd','sh','y','col','t','x']),
 r'\.quickPlotSprite\(':(['y','x'],r'\.QuickPlotSprite\(',['x','y']),
 r'\.transPlotSprite\(':(['x','al','y'],r'\.TransPlotSprite\(',['al','x','y']),
 r'\.plotSprite\(':(['x','y'],r'\.PlotSprite\(',['y','x']),
 r'\.scanlinePlotSprite\(':(['m','y','x'],r'\.ScanlinePlotSprite\(',['m','y','x']),
 r'\.scanlineRotatePlotSprite\(':(['w','ls','zoom','ll','x','ax','h','y','ay','ang'],r'\.ScanlineRotatePlotSprite\(',['ang','w','ls','h','ay','zoom','ax','x','y','ll']),
 r'\.rotatePlotSprite\(':(['y','h','zoom','ax','x','w','th','ay'],r'\.RotatePlotSprite\(',['y','th','zoom','ax','ay','w','h','x']),
 r'\.objRender\(':(['a0','a1','a2','a3','a4','a5','a6'],r'\.DrawSimple\(',['a0','a1','a2','a3','a4','a5','a6']),
 r'\.initWH\(':(['w','h'],r'\.InitWH\(',['h','w']),
 r'\.draw\(':(['y','x','_'],r'\.Draw\(',['x','y']),
 r'new PixMap\(':(['_','w','h'],r'\.NewPixMap\(',['w','h']),
 r'new Pix32\(':(['w','h'],r'\.NewPix321\(',['w','h']),
 r'new Pix32\((?=[^)]*,[^)]*,)':(['jag','name','n'],r'\.NewPix323\(',['jag','name','n']),
 r'new Pix8\(':(['jag','name','n'],r'\.NewPix8\(',['jag','name','n']),
 r'new PixFont\(':(['name','jag'],r'\.NewPixFont\(',['jag','name']),
}
def calls(src, pat):
    out=[]
    for m in re.finditer(pat, src):
        i=m.end(); depth=1; args=[]; cur=''; instr=False
        while depth>0:
            ch=src[i]
            if instr:
                cur+=ch
                if ch=='\\': cur+=src[i+1]; i+=1
                elif ch=='"': instr=False
            elif ch=='"': instr=True; cur+=ch
            elif ch in '([{': depth+=1; cur+=ch
            elif ch in ')]}':
                depth-=1
                if depth>0: cur+=ch
            elif ch==',' and depth==1: args.append(cur.strip()); cur=''
            else: cur+=ch
            i+=1
        if cur.strip(): args.append(cur.strip())
        out.append((src.count('\n',0,m.start())+1,args))
    return out
def norm(a):
    a=a.strip()
    if re.fullmatch(r'-?(0[xX][0-9a-fA-F]+|\d+)', a): return str(int(a,0))
    m=re.fullmatch(r'\((byte|short|int)\) (-?\d+)',a)
    if m: return m.group(2)
    if a.startswith('"') and a.endswith('"') and a.count('"')==2: return a
    if a in('true','false'): return a
    return '?'
def strip_comments(s):
    return re.sub(r"(?m)^[ \t]*//.*$", "", s)
def load(files):
    src=''; starts=[]
    for f in files:
        starts.append((src.count('\n'), f.rsplit('/',1)[-1]))
        src+=strip_comments(open(f).read())+'\n'
    return src, starts
def where(starts, line):
    # "<file>:<line>" for a line of the concatenated source
    for first,name in reversed(starts):
        if line>first: return '%s:%d'%(name,line-first)
js,jstarts=load(J); gs,gstarts=load(G)
total=0; bad=0
for jn,(jo,gn,go) in MAP.items():
    jc=collections.Counter(); gc=collections.Counter(); jl=collections.defaultdict(list); gl=collections.defaultdict(list)
    for line,args in calls(js,jn):
        if len(args)!=len(jo): continue
        k=tuple(sorted((s,norm(v)) for s,v in zip(jo,args) if s!='_')); jc[k]+=1; jl[k].append(line)
    for line,args in calls(gs,gn):
        if len(args)!=len(go): continue
        k=tuple(sorted((s,norm(v)) for s,v in zip(go,args) if s!='_')); gc[k]+=1; gl[k].append(line)
    nj=sum(jc.values()); ng=sum(gc.values()); total+=nj
    dj=jc-gc; dg=gc-jc
    print(f'{jn} / {gn}: java {nj} go {ng} unmatched java {sum(dj.values())} go {sum(dg.values())}')
    for k in dj: print('   J', [where(jstarts,l) for l in jl[k]], dict(k)); bad+=dj[k]
    for k in dg: print('   G', [where(gstarts,l) for l in gl[k]], dict(k))
print('total java calls', total, 'unmatched', bad)
