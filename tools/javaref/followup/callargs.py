import re, sys, collections
J=sys.argv[1]; G=sys.argv[2]
# semantic argument names in each side's positional order
MAP={
 # rev 245.2: Java orders from the parameter names of jagex2/graphics @176a85f,
 # Go orders from pkg/jagex2/graphics (both pinned by running Fuzz2D).
 'fillRect':(['y','h','x','w','col'],'FillRect',['y','x','col','w','h']),
 'fillRectTrans':(['x','h','y','col','al','w'],'FillRectTrans',['y','al','h','w','col','x']),
 'drawRect':(['x','h','y','w','col'],'DrawRect',['x','col','h','y','w']),
 'drawRectTrans':(['w','x','y','al','col','h'],'DrawRectTrans',['h','col','x','y','w','al']),
 'hline':(['y','w','x','col'],'HLine',['col','y','w','x']),
 'hlineTrans':(['col','y','al','w','x'],'HLineTrans',['y','w','col','x','al']),
 'vline':(['col','x','h','y'],'VLine',['col','y','h','x']),
 'vlineTrans':(['x','col','h','al','y'],'VLineTrans',['x','y','al','h','col']),
 'drawString':(['t','col','x','y'],'DrawString',['x','y','col','t']),
 'centreString':(['col','x','y','t'],'CentreString',['y','col','t','x']),
 'drawStringTag':(['col','x','y','sh','t'],'DrawStringTaggable',['x','y','t','sh','col']),
 'centreStringTag':(['sh','y','col','x','t'],'DrawStringTaggableCenter',['x','col','sh','y','t']),
 'centreStringWave':(['x','col','y','t','ph'],'DrawCenteredWave',['ph','x','y','col','t']),
 'drawStringAntiMacro':(['sd','col','t','y','x','sh'],'DrawStringTooltip',['sd','sh','y','col','t','x']),
 'quickPlotSprite':(['x','y'],'QuickPlotSprite',['x','y']),
 'transPlotSprite':(['al','y','x'],'DrawAlpha',['al','x','y']),
 'plotSprite':(['x','y'],'PlotSprite',['y','x']),
}
def calls(src, name):
    out=[]
    for m in re.finditer(r'\.'+name+r'\(', src):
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
js=open(J).read(); gs=open(G).read()
total=0; bad=0
for jn,(jo,gn,go) in MAP.items():
    jc=collections.Counter(); gc=collections.Counter(); jl=collections.defaultdict(list); gl=collections.defaultdict(list)
    for line,args in calls(js,jn):
        if len(args)!=len(jo): continue
        k=tuple(sorted((s,norm(v)) for s,v in zip(jo,args))); jc[k]+=1; jl[k].append(line)
    for line,args in calls(gs,gn):
        if len(args)!=len(go): continue
        k=tuple(sorted((s,norm(v)) for s,v in zip(go,args))); gc[k]+=1; gl[k].append(line)
    nj=sum(jc.values()); ng=sum(gc.values()); total+=nj
    dj=jc-gc; dg=gc-jc
    print(f'{jn}/{gn}: java {nj} go {ng} unmatched java {sum(dj.values())} go {sum(dg.values())}')
    for k in dj: print('   J', jl[k], dict(k)); bad+=dj[k]
    for k in dg: print('   G', gl[k], dict(k))
print('total java calls', total, 'unmatched', bad)
