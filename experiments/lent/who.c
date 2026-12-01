// Who may put an address in lParam: this process and another one, by SendMessage and PostMessage, at the messages
// whose lParam is memory. The receiver prints what reached it and whether it may read there; it never dereferences.
#include <windows.h>
#include <stdio.h>
#include <string.h>
static int readable(LPARAM l){ MEMORY_BASIC_INFORMATION m; return VirtualQuery((void*)l,&m,sizeof m)&&m.State==MEM_COMMIT&&!(m.Protect&(PAGE_NOACCESS|PAGE_GUARD)); }
static LRESULT CALLBACK P(HWND h, UINT m, WPARAM w, LPARAM l){
  switch(m){ case WM_NOTIFY: case WM_COPYDATA: case WM_SETTEXT: case WM_GETMINMAXINFO: case WM_WINDOWPOSCHANGED: case WM_USER+1: case WM_CREATE: case WM_MEASUREITEM: case WM_DRAWITEM:
    printf("   received %-4u l=%s%s\n", m, l==1234567?"the integer sent":"another address", readable(l)?", readable":", not readable"); fflush(stdout); if(m!=WM_CREATE) return 0; return 0;
    case WM_APP: PostQuitMessage(0); return 0; }
  return DefWindowProcA(h,m,w,l); }
int main(int n,char**v){ setvbuf(stdout,0,_IONBF,0);
  UINT ms[]={WM_NOTIFY,WM_COPYDATA,WM_SETTEXT,WM_GETMINMAXINFO,WM_MEASUREITEM,WM_DRAWITEM,WM_USER+1};
  if(n>1){ HWND h=(HWND)(ULONG_PTR)_strtoui64(v[1],0,10); for(int i=0;i<7;i++){ SetLastError(0); DWORD_PTR r=0; printf(" other process: SendMessage %u\n",ms[i]); LRESULT s=SendMessageTimeoutA(h,ms[i],0,1234567,SMTO_NORMAL,1000,&r); printf("   answered %d error %lu\n",(int)s,GetLastError());
      SetLastError(0); printf(" other process: PostMessage %u\n",ms[i]); BOOL b=PostMessageA(h,ms[i],0,1234567); printf("   answered %d error %lu\n",b,GetLastError()); Sleep(50);} PostMessageA(h,WM_APP,0,0); return 0; }
  WNDCLASSA c={0}; c.lpfnWndProc=P; c.lpszClassName="OroLent"; RegisterClassA(&c);
  printf(" creating\n"); HWND h=CreateWindowExA(0,"OroLent","name",WS_OVERLAPPEDWINDOW,1,2,300,200,0,0,0,0);
  for(int i=0;i<7;i++){ if(ms[i]==WM_GETMINMAXINFO||ms[i]==WM_WINDOWPOSCHANGED||ms[i]==WM_SETTEXT||1){ SetLastError(0); printf(" this process: SendMessage %u\n",ms[i]); SendMessageA(h,ms[i],0,1234567);
     SetLastError(0); printf(" this process: PostMessage %u\n",ms[i]); BOOL b=PostMessageA(h,ms[i],0,1234567); printf("   answered %d error %lu\n",b,GetLastError()); MSG g; while(PeekMessageA(&g,0,0,0,PM_REMOVE)) DispatchMessageA(&g);} }
  char cmd[600],self[400]; GetModuleFileNameA(0,self,400); sprintf(cmd,"\"%s\" %llu",self,(unsigned long long)(ULONG_PTR)h); STARTUPINFOA si={sizeof si}; PROCESS_INFORMATION pi;
  CreateProcessA(0,cmd,0,0,TRUE,0,0,0,&si,&pi); MSG g; DWORD t0=GetTickCount(); while(GetMessageA(&g,0,0,0)>0) DispatchMessageA(&g); return 0; }
