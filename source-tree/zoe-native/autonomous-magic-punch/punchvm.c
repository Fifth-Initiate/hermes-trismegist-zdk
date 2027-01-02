/* Native 12x80 punch-card virtual machine; Churchill, Biderman, Herrick (2019), Table II & III. */
#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <string.h>
#include <inttypes.h>
#include <errno.h>
#include <limits.h>
#include <math.h>
#include "program_builtin.h"
#include "setup_builtin.h"
#define CARD 120
#define NC 42
#define NS 60
typedef struct { unsigned char b[CARD]; } Card;
typedef struct { int sym; char col,owner; int tap; int64_t size; } Cell;
typedef struct { uint64_t epoch,turn,steps; unsigned clock,bank; int controller; size_t head,n; int64_t origin; double phase; } BufferSlot;
typedef struct { BufferSlot candidate,returning; double phase,forward,reciprocal,common,quadrature,closure; unsigned duration,expected; uint64_t committed; } Doppler;
typedef struct { Card prog[NC],setup[NS]; int rule[3][19],clock[4],edge[2]; Cell *t; size_t n,cap,head; int64_t origin; unsigned bank,phase,change,halt; char col; uint64_t turns,steps,start; int selected; uint32_t genome,complement; unsigned pairing,gamete_a,gamete_b; Card ordinary_bus[32]; int route[NC]; Doppler doppler; Cell *return_tape; } VM;
static void fail(const char *s){fputs(s,stderr);fputc('\n',stderr);exit(2);}
static int mask(const Card *c,int col){int m=0;for(int r=0;r<12;r++) if(c->b[r*10+col/8]&(128>>(col%8)))m|=1<<r;return m;}
static char readcol(const Card*c,int n){int m=mask(c,n);if(!m)return ' ';for(int i=0;i<=9;i++)if(m==(1<<(i+2)))return '0'+i;for(int i=1;i<=9;i++){if(m==(1|(1<<(i+2))))return 'A'+i-1;if(m==(2|(1<<(i+2))))return 'J'+i-1;}for(int i=2;i<=9;i++)if(m==(4|(1<<(i+2))))return 'S'+i-2;fail("invalid punched column");return 0;}
static int digit(const Card*c,int n){char d=readcol(c,n);if(d<'0'||d>'9')fail("expected numeric punch");return d-'0';}
static int num(const Card*c,int n){return 10*digit(c,n)+digit(c,n+1);}
static int side(char c){if(c=='G')return 0;if(c=='W')return 1;fail("invalid boundary colour");return -1;}
static void load_cards(const char *path,Card*c,size_t n){FILE*f=fopen(path,"rb");if(!f){perror(path);exit(2);}if(fread(c,CARD,n,f)!=n||fgetc(f)!=EOF)fail("wrong deck length");fclose(f);for(size_t i=0;i<n;i++)for(int j=0;j<80;j++)readcol(c+i,j);}
static void load(VM*v,const char*p,const char*s){if(p)load_cards(p,v->prog,NC);else memcpy(v->prog,program_builtin,sizeof v->prog);if(s)load_cards(s,v->setup,NS);else memcpy(v->setup,setup_builtin,sizeof v->setup);for(int q=0;q<3;q++)for(int a=0;a<19;a++)v->rule[q][a]=-1;v->edge[0]=v->edge[1]=-1;int clocks=0;for(int i=0;i<NC;i++){Card*c=v->prog+i;char op=readcol(c,0);if(op=='T'){int q=digit(c,1),a=num(c,2),b=num(c,4),tap=digit(c,7);char col=readcol(c,6),kind=readcol(c,8);if(q<1||q>2||a<1||a>18||b<1||b>19||tap>1||(col!='G'&&col!='W'&&col!='B')||kind!=(tap?'X':'R')||v->rule[q][a]>=0||((col=='B')!=(b==19))||(b==19&&tap))fail("illegal or duplicate transition card");v->rule[q][a]=i;}else if(op=='C'){if(clocks>=4||readcol(c,1)!="IBVS"[clocks])fail("invalid spell clock");v->clock[clocks++]=i;}else if(op=='E'){int e=side(readcol(c,1));if(v->edge[e]>=0||num(c,2)!=20+e||num(c,4)<1||num(c,4)>18)fail("invalid edge");v->edge[e]=i;}else fail("unknown card");}for(int q=1;q<=2;q++)for(int a=1;a<=18;a++)if(v->rule[q][a]<0)fail("incomplete deck");if(clocks!=4||v->edge[0]<0||v->edge[1]<0)fail("incomplete clock or edges");for(int i=0;i<NS;i++)if(readcol(&v->setup[i],0)!='D'||num(&v->setup[i],1)!=i+1)fail("invalid setup inventory card");}
/* AAC pairing: 12 actual same-read Rotlung pairs in the source deck,
   choose ten as A/A homologs, the remaining nine cards as C. All 29
   original ordinary cards are inherited; the 7 switch and 6 infrastructure
   cards retain original bytes. The 19-bit gamete selector and complement
   give a lossless split and reunion, not a deletion or replacement rule. */
typedef struct { int read,first,second; } Pair;
static unsigned rev5(unsigned x){unsigned y=0;for(unsigned i=0;i<5;i++)y=(y<<1)|((x>>i)&1U);return y;}
static void breed(VM*v,uint32_t mask19,unsigned rank){
 if(mask19>=1U<<19||rank>=66)fail("invalid 19-bit selector or pairing rank");
 Pair pairs[12];int np=0;uint64_t normal=0,chosen=0,other=0,paired=0;
 for(int q=1;q<=2;q++)for(int a=1;a<=18;a++){int i=v->rule[q][a];if(readcol(v->prog+i,8)=='R')normal|=UINT64_C(1)<<i;}
 for(int a=1;a<=18;a++){int x=v->rule[1][a],y=v->rule[2][a];if(readcol(v->prog+x,8)=='R'&&readcol(v->prog+y,8)=='R'){if(np>=12)fail("unexpected homolog count");pairs[np++]=(Pair){a,x,y};}}
 if(np!=12)fail("source deck must have twelve same-read ordinary pairs");
 /* The 66 rank choices index the two omitted homolog pair positions. */
 int omit1=-1,omit2=-1;unsigned k=0;
 for(int i=0;i<12;i++)for(int j=i+1;j<12;j++)if(k++==rank){omit1=i;omit2=j;}
 if(omit1<0)fail("pairing rank");
 int bit=0;
 for(int i=0;i<12;i++)if(i!=omit1&&i!=omit2){int x=pairs[i].first,y=pairs[i].second;paired|=(UINT64_C(1)<<x)|(UINT64_C(1)<<y);
  if((mask19>>bit++)&1U){chosen|=UINT64_C(1)<<y;other|=UINT64_C(1)<<x;}else{chosen|=UINT64_C(1)<<x;other|=UINT64_C(1)<<y;}}
 for(int i=0;i<NC;i++)if(((normal&~paired)>>i)&1U){if((mask19>>bit++)&1U)chosen|=UINT64_C(1)<<i;else other|=UINT64_C(1)<<i;}
 if(bit!=19||(chosen&other)||(chosen|other)!=normal)fail("genome conservation failed");
 Card a[29],b[29],child[NC];int ai[29],bi[29];unsigned an=0,bn=0;
 for(int i=0;i<NC;i++){if((chosen>>i)&1U){ai[an]=i;a[an++]=v->prog[i];}
  else if((other>>i)&1U){bi[bn]=i;b[bn++]=v->prog[i];}else child[i]=v->prog[i];}
 for(unsigned i=0;i<an;i++)child[ai[i]]=a[i];
 for(unsigned i=0;i<bn;i++)child[bi[i]]=b[i];
 if(an+bn!=29||memcmp(child,v->prog,sizeof child)!=0)fail("child deck failed exact return");
 memcpy(v->prog,child,sizeof child);
 /* The conserved 29 ordinary cards are addressed in the 32-cell binary
    bus, using the original 23 <-> 29 reflection. The other three logical
    addresses are reserved (0,30,31). The logical controller index remains
    exact; physical slot = reverse5(logical address). */
 memset(v->ordinary_bus,0,sizeof v->ordinary_bus);
 unsigned slot=1;
 for(int i=0;i<NC;i++){v->route[i]=-1;if((normal>>i)&1U){unsigned addr=rev5(slot++);v->ordinary_bus[addr]=child[i];v->route[i]=(int)addr;}}
 if(slot!=30)fail("incorrect ordinary bus occupancy");
 if(rev5(23)!=29||rev5(29)!=23||rev5(31)!=31)fail("five-bit reciprocal address failed");
 v->genome=mask19;v->complement=mask19^0x7ffffU;v->pairing=rank;v->gamete_a=an;v->gamete_b=bn;
}
static int64_t distance(size_t a,size_t b){size_t d=a>b?a-b:b-a;if(d>INT64_MAX-4)fail("tape limit");return (int64_t)d;}
static void room(VM*v,size_t n){if(n<=v->cap)return;size_t cap=v->cap?v->cap:16;while(cap<n){if(cap>SIZE_MAX/2/sizeof(Cell))fail("tape memory limit");cap*=2;}Cell*t=realloc(v->t,cap*sizeof *t);if(!t)fail("out of memory");v->t=t;v->cap=cap;}
static void reset(VM*v,const char*s,size_t h,unsigned q){if(q<1||q>2)fail("state must be 1 or 2");v->n=1;const char*p=s;while(*p){char*e;errno=0;long a=strtol(p,&e,10);if(errno||e==p||a<1||a>18||(*e&&*e!=','))fail("tape symbols are 1..18, comma-separated");room(v,v->n+2);v->t[v->n++]=(Cell){(int)a,'W','B',0,0};if(!*e)break;p=e+1;if(!*p)fail("trailing comma");}if(v->n<2||h>=v->n-1)fail("head outside input tape");v->head=h+1;room(v,v->n+1);v->t[0]=(Cell){num(v->prog+v->edge[0],2),'G','B',0,0};v->t[v->n++]=(Cell){num(v->prog+v->edge[1],2),'W','B',0,0};for(size_t i=0;i<v->n;i++){v->t[i].col=i<v->head?'G':'W';v->t[i].size=distance(i,v->head)+2;}v->origin=-1;v->bank=q;v->phase=v->change=v->halt=0;v->turns=v->steps=v->start=0;v->selected=-1;v->col=' ';free(v->return_tape);v->return_tape=NULL;memset(&v->doppler,0,sizeof v->doppler);}
static int64_t pos(VM*v,size_t k){return v->origin+(int64_t)k;}
static void micro_raw(VM*v){if(v->halt)return;char op=readcol(v->prog+v->clock[v->phase],1);if(op=='I'){v->start=v->turns;Cell a=v->t[v->head];if(a.size!=2||a.owner!='B')fail("head invariant");int sym=a.sym;if(sym==20||sym==21){int e=side(a.col);Card*c=v->prog+v->edge[e];if(sym!=num(c,2)||(e? v->head!=v->n-1:v->head!=0))fail("edge mismatch");sym=num(c,4);room(v,v->n+1);if(!e){memmove(v->t+1,v->t,v->n*sizeof(Cell));v->origin--;v->head++;v->t[0]=(Cell){a.sym,'G','B',0,3};}else v->t[v->n]=(Cell){a.sym,'W','B',0,3};v->n++;}v->selected=v->rule[v->bank][sym];Card*c=v->route[v->selected]>=0?v->ordinary_bus+v->route[v->selected]:v->prog+v->selected;v->col=readcol(c,6);v->change=digit(c,7);for(size_t i=0;i<v->n;i++)v->t[i].owner='B';v->t[v->head]=(Cell){num(c,4),v->col,'A',(int)v->change,2};v->phase=1;}else if(op=='B'){for(size_t i=0;i<v->n;i++)if(v->t[i].col==v->col)v->t[i].size+=2;v->t[v->head].tap=0;v->phase=v->change?3:2;}else if(op=='V'){if(v->col=='B'){v->halt=1;v->steps++;}else v->phase=3;}else if(op=='S'){for(size_t i=0;i<v->n;i++)v->t[i].size--;if(v->col=='W'){if(!v->head)fail("left edge invariant");v->head--;}else{v->head++;if(v->head>=v->n)fail("right edge invariant");}v->bank=1+((v->bank-1+v->turns+1-v->start)%2);for(size_t i=0;i<v->n;i++)if(v->t[i].size!=distance(i,v->head)+2)fail("size invariant");v->steps++;v->phase=0;}else fail("invalid clock");v->turns++;}
/* The two spare bus addresses are a circulating candidate/return pair.
   The native spell-clock period determines D; no external waveform or
   benchmark chooses a card.  Common shear preserves relative phase, and
   reciprocal shear returns the original orientation. */
static const double tau=6.283185307179586476925286766559;
static double phase_wrap(double x){return remainder(x,tau);}
static BufferSlot slot(const VM*v,double phase){return (BufferSlot){v->doppler.committed,v->turns,v->steps,v->phase,v->bank,v->selected,v->head,v->n,v->origin,phase};}
static void micro(VM*v){
 if(v->halt)return;
 VM next=*v;
 next.t=NULL;next.cap=0;room(&next,v->n);memcpy(next.t,v->t,v->n*sizeof(Cell));
 micro_raw(&next);
 Doppler*d=&next.doppler;
 if(v->phase==0){ /* The decoded source card determines the full spell interval. */
  d->expected=next.change||next.col=='B'?3:4;
 }
 if(next.steps!=v->steps){
  uint64_t duration=next.turns-next.start;
  if(duration!=d->expected||duration<3||duration>4)fail("Doppler clock transport mismatch");
  d->duration=(unsigned)duration;
  double shear=tau*log2(4.0/(double)duration);
  double prior=d->phase;
  d->forward=phase_wrap(prior+shear);
  d->reciprocal=phase_wrap(prior-shear);
  d->common=cos(shear);d->quadrature=sin(shear);
  d->closure=phase_wrap(d->forward-shear-prior);
  if(!isfinite(d->closure)||fabs(d->closure)>1e-12||
     fabs(d->common*d->common+d->quadrature*d->quadrature-1.0)>1e-12)
      fail("Doppler reciprocal closure failed");
  d->phase=d->forward;d->committed++;
 }
 /* Commit only the native candidate that reaches the next clock state.
    Retain the actual prior tape and clock state for reciprocal inspection. */
 d->returning=slot(v,v->doppler.phase);
 d->candidate=slot(&next,d->phase);
 free(v->return_tape);next.return_tape=v->t;*v=next;
}
static void step(VM*v){uint64_t n=v->steps;while(!v->halt&&v->steps==n)micro(v);}
static void state(VM*v){printf("{\"genome\":%u,\"complement\":%u,\"pairing\":%u,\"gamete_a\":%u,\"gamete_b\":%u,\"state\":%u,\"head\":%"PRId64",\"turns\":%"PRIu64",\"steps\":%"PRIu64",\"phase\":%u,\"halted\":%s,\"controller\":%d,\"tokens\":[",v->genome,v->complement,v->pairing,v->gamete_a,v->gamete_b,v->bank,pos(v,v->head),v->turns,v->steps,v->phase,v->halt?"true":"false",v->selected+1);for(size_t i=0;i<v->n;i++){Cell*t=v->t+i;printf("%s{\"position\":%"PRId64",\"symbol\":%d,\"colour\":\"%c\",\"size\":%"PRId64",\"owner\":\"%c\",\"tapped\":%s}",i?",":"",pos(v,i),t->sym,t->col,t->size,t->owner,t->tap?"true":"false");}printf("],\"doppler\":{\"committed\":%"PRIu64",\"duration\":%u,\"expected\":%u,\"phase\":%.17g,\"forward\":%.17g,\"reciprocal\":%.17g,\"common\":%.17g,\"quadrature\":%.17g,\"closure\":%.17g,\"candidate_slot\":30,\"return_slot\":31,\"physical_candidate\":%u,\"physical_return\":%u,\"candidate_turn\":%"PRIu64",\"return_turn\":%"PRIu64",\"return_head\":%zu,\"return_size\":%zu},\"return_tokens\":[",v->doppler.committed,v->doppler.duration,v->doppler.expected,v->doppler.phase,v->doppler.forward,v->doppler.reciprocal,v->doppler.common,v->doppler.quadrature,v->doppler.closure,rev5(30),rev5(31),v->doppler.candidate.turn,v->doppler.returning.turn,v->doppler.returning.head,v->doppler.returning.n);for(size_t i=0;i<v->doppler.returning.n;i++){Cell*t=v->return_tape+i;printf("%s{\"position\":%"PRId64",\"symbol\":%d,\"colour\":\"%c\",\"size\":%"PRId64",\"owner\":\"%c\",\"tapped\":%s}",i?",":"",v->doppler.returning.origin+(int64_t)i,t->sym,t->col,t->size,t->owner,t->tap?"true":"false");}puts("]}");fflush(stdout);}
/* Same-build, local emulator flash. Never serialise live pointers. */
static void flash_save(VM *v,const char *path){
 if(!path)fail("flash path required");
 FILE *f=fopen(path,"wb");if(!f)fail("flash open");
 VM copy=*v;copy.t=NULL;copy.return_tape=NULL;copy.cap=0;
 if(fwrite("ZOEVM1",1,6,f)!=6||fwrite(&copy,sizeof copy,1,f)!=1||
    fwrite(v->t,sizeof(Cell),v->n,f)!=v->n||
    (v->doppler.returning.n&&fwrite(v->return_tape,sizeof(Cell),v->doppler.returning.n,f)!=v->doppler.returning.n)||fclose(f))
    fail("flash write");
}
static void flash_load(VM *v,const char *path){
 if(!path)fail("flash path required");
 FILE *f=fopen(path,"rb");if(!f)fail("flash open");
 char magic[6];VM x;
 if(fread(magic,1,6,f)!=6||memcmp(magic,"ZOEVM1",6)||fread(&x,sizeof x,1,f)!=1)fail("flash format");
 if(x.t||x.return_tape||x.cap||x.n<3||x.n>10000000||x.head>=x.n||
    x.doppler.returning.n>10000000||x.bank<1||x.bank>2||x.phase>3||
    x.genome>0x7ffff||x.pairing>=66||x.selected < -1||x.selected>=NC||
    memcmp(x.prog,v->prog,sizeof x.prog)||memcmp(x.setup,v->setup,sizeof x.setup)||
    memcmp(x.rule,v->rule,sizeof x.rule)||memcmp(x.clock,v->clock,sizeof x.clock)||
    memcmp(x.edge,v->edge,sizeof x.edge)||memcmp(x.route,v->route,sizeof x.route)||
    memcmp(x.ordinary_bus,v->ordinary_bus,sizeof x.ordinary_bus))fail("flash invariant");
 x.t=NULL;x.return_tape=NULL;room(&x,x.n);
 if(fread(x.t,sizeof(Cell),x.n,f)!=x.n)fail("flash tape");
 if(x.doppler.returning.n){
   x.return_tape=calloc(x.doppler.returning.n,sizeof(Cell));
   if(!x.return_tape||fread(x.return_tape,sizeof(Cell),x.doppler.returning.n,f)!=x.doppler.returning.n)fail("flash return tape");
 }
 if(fgetc(f)!=EOF||fclose(f))fail("flash length");
 free(v->t);free(v->return_tape);*v=x;
}
static void printcard(Card*c){for(int r=0;r<12;r++){for(int i=0;i<80;i++)putchar(c->b[r*10+i/8]&(128>>(i%8))?'1':'0');putchar('\n');}for(int i=0;i<80;i++)putchar(readcol(c,i));putchar('\n');fflush(stdout);}
static uint64_t u(const char*s){char*e;errno=0;if(!s||!*s||*s=='-')fail("invalid unsigned integer");uint64_t n=strtoull(s,&e,10);if(errno||*e)fail("invalid unsigned integer");return n;}
int main(int argc,char**argv){VM v={0};const char*p=NULL,*s=NULL,*t="17";size_t h=0;unsigned q=1;uint64_t n=UINT64_MAX;uint32_t genome=0;unsigned pairing=0;int interactive=0,trace=0;for(int i=1;i<argc;i++){if(!strcmp(argv[i],"--interactive"))interactive=1;else if(!strcmp(argv[i],"--trace"))trace=1;else if(i+1>=argc)fail("missing argument");else if(!strcmp(argv[i],"--deck"))p=argv[++i];else if(!strcmp(argv[i],"--setup"))s=argv[++i];else if(!strcmp(argv[i],"--tape"))t=argv[++i];else if(!strcmp(argv[i],"--head"))h=(size_t)u(argv[++i]);else if(!strcmp(argv[i],"--state"))q=(unsigned)u(argv[++i]);else if(!strcmp(argv[i],"--steps"))n=u(argv[++i]);else if(!strcmp(argv[i],"--genome")){uint64_t x=u(argv[++i]);if(x>0x7ffff)fail("genome exceeds 19 bits");genome=(uint32_t)x;}else if(!strcmp(argv[i],"--pairing")){uint64_t x=u(argv[++i]);if(x>=66)fail("pairing exceeds 65");pairing=(unsigned)x;}else fail("unknown option");}load(&v,p,s);breed(&v,genome,pairing);reset(&v,t,h,q);if(interactive){char line[65536];state(&v);while(fgets(line,sizeof line,stdin)){char*cmd=strtok(line," \t\r\n"),*arg=strtok(NULL," \t\r\n");if(!cmd)continue;if(!strcmp(cmd,"quit"))break;else if(!strcmp(cmd,"pulse")){micro(&v);state(&v);}else if(!strcmp(cmd,"step")){step(&v);state(&v);}else if(!strcmp(cmd,"run")){n=arg?u(arg):100;while(n--&&!v.halt)step(&v);state(&v);}else if(!strcmp(cmd,"breed")){char *b=strtok(NULL," \t\r\n");uint64_t g=u(arg),k=b?u(b):0;if(g>0x7ffff||k>=66)fail("invalid breeding parameters");breed(&v,(uint32_t)g,(unsigned)k);state(&v);}else if(!strcmp(cmd,"flash_save")){flash_save(&v,arg);state(&v);}else if(!strcmp(cmd,"flash_load")){flash_load(&v,arg);state(&v);}else if(!strcmp(cmd,"state"))state(&v);else if(!strcmp(cmd,"card")){n=u(arg);if(n<1||n>NC)fail("card 1..42");printcard(v.prog+n-1);}else if(!strcmp(cmd,"setup")){n=u(arg);if(n<1||n>NS)fail("setup card 1..60");printcard(v.setup+n-1);}else if(!strcmp(cmd,"load")){char*a=strtok(NULL," \t\r\n"),*b=strtok(NULL," \t\r\n");if(!arg)fail("load tape [head] [state]");reset(&v,arg,a?(size_t)u(a):0,b?(unsigned)u(b):1);state(&v);}else fail("unknown command");}}else{while(n--&&!v.halt){step(&v);if(trace)state(&v);}if(!trace)state(&v);}free(v.t);free(v.return_tape);return 0;}
