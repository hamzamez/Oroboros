# depth.py JAVAP FILE.class…: the deepest stack of each method, found again from what javap prints, and compared with what the class file says. On javac's files it must agree too.
import re,subprocess,sys
def size(d):  # words of each type of a descriptor's list
    return [2 if t in 'JD' else 1 for t in re.findall(r'\[+(?:L[^;]*;|.)|L[^;]*;|.',d)]
def member(c):
    m=re.search(r':(\(.*\)\S+|\S+)\s*$',c); return m.group(1)
def rise(o,c):
    if o.startswith('invoke'):
        d=member(c); a,r=d[1:].split(')'); return (0 if r=='V' else size(r)[0])-sum(size(a))-(o!='invokestatic')
    if o=='putstatic': return -size(member(c))[0]
    if o=='getstatic': return size(member(c))[0]
    if o=='ldc': return 1
    if o=='ldc2_w': return 2
    t=o[0]; w=2 if t in 'ld' else 1
    if o in('dup','new','aconst_null','bipush','sipush','ldc_w') or re.match(r'iconst',o): return 1
    if o in('lconst_0','lconst_1','dconst_0','dconst_1'): return 2
    if o in('pop','athrow','ifeq','ifne','iflt','ifge','ifgt','ifle','ifnull','ifnonnull','tableswitch','lookupswitch','monitorenter'): return -1
    if o.startswith('if_'): return -2
    if o=='pop2': return -2
    if o in('goto','iinc','return','newarray','anewarray','arraylength','checkcast','instanceof','nop','swap','ineg','lneg','dneg','i2b','i2s','i2c','l2d','d2l','goto_w','iinc_w'): return 0
    if o in('i2l','i2d'): return 1
    if o in('l2i','d2i'): return -1
    if o in('lcmp','dcmpl','dcmpg'): return -3
    if o.endswith('return'): return -w
    if re.match(r'.aload$',o): return (2 if t in 'ld' else 1)-2
    if re.match(r'.astore$',o): return -2-w
    if re.match(r'.load(_\d|_w)?$',o): return w
    if re.match(r'.store(_\d|_w)?$',o): return -w
    if re.match(r'.(shl|shr|ushr)$',o): return -1
    if re.match(r'.(add|sub|mul|div|rem|and|or|xor)$',o): return -w
    raise Exception('unknown '+o)
def methods(path):
    out=subprocess.run([sys.argv[1],'-c','-v','-p',path],capture_output=True,text=True,encoding='utf8',errors='replace').stdout
    name=None; got={}; code=None
    for l in out.split('\n'):
        m=re.match(r'  (?! )(.*)\((.*)\).*;$',l)
        if m: name=m.group(1).split()[-1]
        m=re.match(r'\s+stack=(\d+), locals=(\d+)',l)
        if m: code={}; got[name]=(int(m.group(1)),int(m.group(2)),code)
        m=re.match(r'\s*(\d+): (\w+)(.*)$',l)
        if m and code is not None and re.match(r' {6,}',l): code[int(m.group(1))]=(m.group(2),m.group(3))
        if re.match(r'\s+(LineNumberTable|StackMapTable|Exception table)',l): code=None
    return got
def deepest(code):
    at=sorted(code); nxt=dict(zip(at,at[1:])); seen={}; todo=[(0,0)]; top=0
    while todo:
        k,d=todo.pop()
        if k in seen:
            if seen[k]!=d: raise Exception('two depths at %d'%k)
            continue
        seen[k]=d; o,c=code[k]; e=d+rise(o,c); top=max(top,e)
        if e<0: raise Exception('below nothing at %d'%k)
        if o.startswith('if') or o.startswith('goto'): todo.append((int(c.split('//')[0].split()[0]),e))
        if not(o.startswith('goto') or o.endswith('return') or o=='athrow'): todo.append((nxt[k],e))
    return top
if __name__=='__main__':
    bad=0; n=0
    for p in sys.argv[2:]:
        for name,(s,l,c) in methods(p).items():
            if any(o in('tableswitch','lookupswitch','invokedynamic') for o,_ in c.values()): print(p,name,'not asked'); continue
            d=deepest(c); n+=1
            if d!=s: bad+=1; print(p,name,'says',s,'is',d)
    print(n,'methods,',bad,'wrong')
