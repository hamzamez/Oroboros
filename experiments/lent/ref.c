#include <windows.h>
#include <commctrl.h>
#include <stdio.h>
#include <stddef.h>
static HWND list;
static LRESULT CALLBACK P(HWND h, UINT m, WPARAM w, LPARAM l){
  switch(m){
  case WM_CREATE: { CREATESTRUCTA*c=(void*)l; printf("create %d %s\n",c->cx,c->lpszName); return 0; }
  case WM_GETMINMAXINFO: { MINMAXINFO*i=(void*)l; i->ptMinTrackSize.x=400; return 0; }
  case WM_NOTIFY: { NMHDR*n=(void*)l; if(n->code==LVN_ITEMCHANGED){ NMLISTVIEW*v=(void*)l; if((v->uNewState&~v->uOldState)&LVIS_SELECTED) printf("selected %d\n",v->iItem);} return 0; }
  case WM_COPYDATA: { COPYDATASTRUCT*c=(void*)l; printf("data %lu %.*s\n",c->cbData,(int)c->cbData,(char*)c->lpData); return 1; }
  } return DefWindowProcA(h,m,w,l); }
int main(){ INITCOMMONCONTROLSEX ic={sizeof ic,1}; InitCommonControlsEx(&ic);
 WNDCLASSA c={0}; c.lpfnWndProc=P; c.lpszClassName="OroLent"; RegisterClassA(&c);
 HWND h=CreateWindowExA(0,"OroLent","name",WS_OVERLAPPEDWINDOW,1,2,300,200,0,0,0,0);
 RECT r; GetWindowRect(h,&r); printf("width %ld\n",r.right-r.left);
 list=CreateWindowExA(0,"SysListView32","",WS_CHILD|LVS_REPORT,0,0,100,100,h,0,0,0);
 for(int i=0;i<3;i++){ LVITEMA it={0}; it.mask=LVIF_TEXT; it.iItem=i; it.pszText="row"; SendMessageA(list,LVM_INSERTITEMA,0,(LPARAM)&it);}
 LVITEMA s={0}; s.state=s.stateMask=LVIS_SELECTED; SendMessageA(list,LVM_SETITEMSTATE,2,(LPARAM)&s);
 COPYDATASTRUCT cd={7,5,"hello"}; SendMessageA(h,WM_COPYDATA,0,(LPARAM)&cd);
 printf("sizes %zu %zu %zu %zu %zu %zu\n",sizeof(NMHDR),sizeof(NMLISTVIEW),sizeof(CREATESTRUCTA),sizeof(MINMAXINFO),sizeof(COPYDATASTRUCT),sizeof(LVITEMA));
 printf("LVM_INSERTITEMA %d LVM_SETITEMSTATE %d LVN_ITEMCHANGED %d\n",LVM_INSERTITEMA,LVM_SETITEMSTATE,LVN_ITEMCHANGED);
 return 0; }
