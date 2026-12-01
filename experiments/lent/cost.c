#include <windows.h>
#include <commctrl.h>
#include <stdio.h>
__declspec(dllimport) void* __cdecl memcpy(void*,const void*,size_t);
static volatile int mode; static volatile long long sink;
static LRESULT CALLBACK P(HWND h, UINT m, WPARAM w, LPARAM l){
  if(m==WM_NOTIFY){ NMLISTVIEW*p=(void*)l;
    if(mode==0) return 0;
    if(mode==1){ if(p->hdr.code==5) sink+=p->iItem; return 0; }
    { NMHDR n; NMLISTVIEW v; memcpy(&n,p,24); if(n.code==5){ memcpy(&v,p,64); sink+=v.iItem; } return 0; } }
  return DefWindowProcA(h,m,w,l); }
int main(){ WNDCLASSA c={0}; c.lpfnWndProc=P; c.lpszClassName="OroLent"; RegisterClassA(&c);
 HWND h=CreateWindowExA(0,"OroLent","n",0,0,0,10,10,0,0,0,0); NMLISTVIEW v={0}; v.hdr.code=5; v.iItem=3; LARGE_INTEGER f,a,b; QueryPerformanceFrequency(&f);
 for(int r=0;r<3;r++) for(int k=0;k<3;k++){ mode=k; QueryPerformanceCounter(&a); for(int i=0;i<2000000;i++) SendMessageA(h,WM_NOTIFY,0,(LPARAM)&v); QueryPerformanceCounter(&b);
   printf("%s %.1f ns\n",k==0?"message alone":k==1?"read in place":"copied out", (b.QuadPart-a.QuadPart)*1e9/f.QuadPart/2e6);} return 0; }
