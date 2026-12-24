"""Which functions the draft names in a DLL that this Windows' own DLL does not export: python gauntlet/stdlib/win32/exports.py, from the repository's root.

The SDK's import libraries say which DLL has a function, and a DLL of the system may not: a program that names one is not started at all. RtlCompareMemory was found so, in the 32-bit kernel32's library and
not in the DLL. The DLLs are read and nothing is loaded. A DLL the machine has not, an api-ms-win-* name among them, which the loader resolves, is counted and not judged.
"""
import struct,re,glob,os,collections,sys
sys.stdout.reconfigure(encoding='utf8')
def exports(p):
    b=open(p,'rb').read(); pe=struct.unpack_from('<I',b,60)[0]; n=struct.unpack_from('<H',b,pe+6)[0]; os_=struct.unpack_from('<H',b,pe+20)[0]; o=pe+24
    magic=struct.unpack_from('<H',b,o)[0]; dd=o+(96 if magic==0x10b else 112); rva=struct.unpack_from('<I',b,dd)[0]
    if rva==0: return set()
    secs=[struct.unpack_from('<IIII',b,o+os_+40*i+8) for i in range(n)]
    def off(r):
        for vs,va,rs,rp in secs:
            if va<=r<va+max(vs,rs): return r-va+rp
    e=off(rva); cnt=struct.unpack_from('<I',b,e+24)[0]; ns=struct.unpack_from('<I',b,e+32)[0]; out=set()
    if not ns: return out
    names=off(ns)
    for i in range(cnt):
        q=off(struct.unpack_from('<I',b,names+4*i)[0]); out.add(b[q:b.index(b'\0',q)].decode('latin1'))
    return out
fs={}
for f in glob.glob('targets/win32/*.oro'):
    for m in re.finditer(r'host (?:expr|stmt) call (\w+)[^\n]*?lib "([^"]+)"',open(f,encoding='utf8').read()): fs[(m[2].lower(),m[1])]=os.path.basename(f)[:-4]
for d in ('System32','SysWOW64'):
    cache={}; miss=collections.defaultdict(list); no=collections.Counter()
    for (dll,n),mod in sorted(fs.items()):
        if dll not in cache:
            p=f'C:/Windows/{d}/{dll}' + ('' if dll.endswith('.dll') else '.dll')
            cache[dll]=exports(p) if os.path.exists(p) else None
        if cache[dll] is None: no[dll]+=1
        elif n not in cache[dll]: miss[dll].append(n)
    print(f'{d}: {len(fs)} functions, {sum(no.values())} in a DLL not there, {sum(map(len,miss.values()))} not exported')
    for k,v in sorted(miss.items(),key=lambda x:-len(x[1])): print(' ',k,*v)
