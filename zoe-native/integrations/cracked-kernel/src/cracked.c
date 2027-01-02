/* Cracked Kernel: exact common raster rails carrying native prime and other fields. */
#define main original_twin_main
#include "original_twin_engine.c"
#undef main
#include <errno.h>
#include <inttypes.h>
#include <math.h>
#include <zlib.h>

#define LIMIT_CELLS 4000000UL
#define LIMIT_PIXELS 80000000UL
static void die(const char *s){fprintf(stderr,"%s\n",s);exit(2);}
static void *alloc(size_t n){void *p=calloc(n?n:1,1);if(!p)die("allocation failed");return p;}
static uint64_t u64(const char*s){char*e;errno=0;unsigned long long v=strtoull(s,&e,10);if(errno||!*s||*e||*s=='-')die("invalid unsigned integer");return v;}
static uint64_t boundary(uint64_t i,uint64_t length,uint64_t n){return (i*length+n-1)/n;}
static uint64_t address_cell(uint64_t px,uint64_t length,uint64_t n){return px*n/length;}
static void be32(unsigned char*b,uint32_t v){b[0]=v>>24;b[1]=v>>16;b[2]=v>>8;b[3]=v;}
static void checked_write(FILE*f,const void*p,size_t n){if(fwrite(p,1,n,f)!=n)die("write failed");}
static FILE*open_out(const char*p){FILE*f=fopen(p,"wb");if(!f)die("cannot open output");return f;}
static void chunk(FILE*f,const char*name,const unsigned char*p,uint32_t n){unsigned char b[4];be32(b,n);checked_write(f,b,4);checked_write(f,name,4);if(n)checked_write(f,p,n);uLong crc=crc32(0,(const unsigned char*)name,4);if(n)crc=crc32(crc,p,n);be32(b,(uint32_t)crc);checked_write(f,b,4);}
/* Source row zero is bottom; the top-to-bottom pixel address is reflected exactly. */
static void png_field(const char*path,const unsigned char*g,size_t nc,size_t nr,size_t w,size_t h){
 if(!w||!h||w<nc||h<nr||w>LIMIT_PIXELS/h)die("raster dimensions cannot carry source cells or exceed pixel budget");
 size_t stride=1+3*w, raw_n=stride*h;unsigned char*raw=alloc(raw_n);
 for(size_t y=0;y<h;y++){size_t row=address_cell(h-1-y,h,nr);unsigned char*q=raw+y*stride+1;for(size_t x=0;x<w;x++){size_t i=address_cell(x,w,nc);memcpy(q+3*x,g+3*(row*nc+i),3);}}
 uLongf zn=compressBound(raw_n);unsigned char*z=alloc(zn);if(compress2(z,&zn,raw,raw_n,Z_BEST_SPEED)!=Z_OK||zn>UINT32_MAX)die("compression failed");free(raw);
 FILE*f=open_out(path);unsigned char signature[8]={137,80,78,71,13,10,26,10};checked_write(f,signature,8);unsigned char ih[13]={0};be32(ih,w);be32(ih+4,h);ih[8]=8;ih[9]=2;chunk(f,"IHDR",ih,13);chunk(f,"IDAT",z,zn);chunk(f,"IEND",NULL,0);if(fclose(f))die("close failed");free(z);
}
static void svg_field(const char*path,const unsigned char*g,size_t nc,size_t nr,size_t w,size_t h){FILE*f=open_out(path);fprintf(f,"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%zu\" height=\"%zu\" viewBox=\"0 0 %zu %zu\" preserveAspectRatio=\"none\" shape-rendering=\"crispEdges\">\n",w,h,nc,nr);for(size_t j=0;j<nr;j++){const unsigned char*r=g+3*(nr-1-j)*nc;for(size_t i=0;i<nc;){size_t k=i+1;while(k<nc&&!memcmp(r+3*i,r+3*k,3))k++;fprintf(f,"<rect x=\"%zu\" y=\"%zu\" width=\"%zu\" height=\"1\" fill=\"#%02x%02x%02x\"/>\n",i,j,k-i,r[3*i],r[3*i+1],r[3*i+2]);i=k;}}fputs("</svg>\n",f);if(fclose(f))die("close failed");}
static void pdf_field(const char*path,const unsigned char*g,size_t nc,size_t nr,size_t w,size_t h){
 char *stream=NULL;size_t sn=0;FILE*s=open_memstream(&stream,&sn);if(!s)die("PDF allocation failed");fprintf(s,"q %.17g 0 0 %.17g 0 0 cm\n",(double)w/nc,(double)h/nr);
 for(size_t j=0;j<nr;j++){const unsigned char*r=g+3*j*nc;for(size_t i=0;i<nc;){size_t k=i+1;while(k<nc&&!memcmp(r+3*i,r+3*k,3))k++;fprintf(s,"%.8f %.8f %.8f rg %zu %zu %zu 1 re f\n",r[3*i]/255.,r[3*i+1]/255.,r[3*i+2]/255.,i,j,k-i);i=k;}}fputs("Q\n",s);if(fclose(s))die("PDF stream failed");uLongf zn=compressBound(sn);unsigned char*z=alloc(zn);if(compress2(z,&zn,(unsigned char*)stream,sn,Z_BEST_SPEED)!=Z_OK)die("PDF compression failed");free(stream);
 FILE*f=open_out(path);long off[5]={0};fputs("%PDF-1.4\n%\342\343\317\323\n",f);off[1]=ftell(f);fputs("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n",f);off[2]=ftell(f);fputs("2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n",f);off[3]=ftell(f);fprintf(f,"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %zu %zu] /Resources << >> /Contents 4 0 R >>\nendobj\n",w,h);off[4]=ftell(f);fprintf(f,"4 0 obj\n<< /Length %lu /Filter /FlateDecode >>\nstream\n",(unsigned long)zn);checked_write(f,z,zn);free(z);fputs("\nendstream\nendobj\n",f);long xref=ftell(f);fputs("xref\n0 5\n0000000000 65535 f \n",f);for(int i=1;i<=4;i++)fprintf(f,"%010ld 00000 n \n",off[i]);fprintf(f,"trailer\n<< /Size 5 /Root 1 0 R >>\nstartxref\n%ld\n%%%%EOF\n",xref);if(fclose(f))die("close failed");
}
static void render(const char*path,const unsigned char*g,size_t nc,size_t nr,size_t w,size_t h){const char*e=strrchr(path,'.');if(!e||!w||!h||w>100000||h>100000)die("invalid output dimensions or extension");if(!strcmp(e,".png"))png_field(path,g,nc,nr,w,h);else if(!strcmp(e,".svg"))svg_field(path,g,nc,nr,w,h);else if(!strcmp(e,".pdf"))pdf_field(path,g,nc,nr,w,h);else die("output must be .png, .svg or .pdf");}
/* P6 is a lossless interchange of actual colors; no browser, canvas, GPU, or plotting library. */
static void token(FILE*f,char*b,size_t cap){int c;do{c=fgetc(f);if(c=='#'){while(c!='\n'&&c!=EOF)c=fgetc(f);}}while(c==' '||c=='\t'||c=='\r'||c=='\n');if(c==EOF)die("missing PPM token");size_t i=0;while(c!=EOF&&c!=' '&&c!='\n'&&c!='\t'&&c!='\r'){if(i+1>=cap)die("long PPM token");b[i++]=c;c=fgetc(f);}b[i]=0;if(c=='\r'){int q=fgetc(f);if(q!='\n')ungetc(q,f);}}
static unsigned char*read_ppm(const char*p,size_t*nc,size_t*nr){FILE*f=fopen(p,"rb");if(!f)die("cannot open input");char t[64];token(f,t,sizeof t);if(strcmp(t,"P6"))die("P6 source required");token(f,t,sizeof t);*nc=u64(t);token(f,t,sizeof t);*nr=u64(t);token(f,t,sizeof t);if(strcmp(t,"255")||!*nc||!*nr||*nc>LIMIT_CELLS/ *nr)die("invalid PPM dimensions/range");unsigned char*g=alloc(3* *nc* *nr);for(size_t j=0;j<*nr;j++)if(fread(g+3*(*nr-1-j)* *nc,3,*nc,f)!=*nc)die("truncated PPM");if(fgetc(f)!=EOF)die("extra PPM bytes");fclose(f);return g;}
static void write_ppm(const char*p,const unsigned char*g,size_t nc,size_t nr){FILE*f=open_out(p);fprintf(f,"P6\n%zu %zu\n255\n",nc,nr);for(size_t j=0;j<nr;j++)checked_write(f,g+3*(nr-1-j)*nc,3*nc);fclose(f);}
/* Four rails: same residue-strike law as original twin mask, factored onto each endpoint. */
static uint64_t inv12(uint64_t p){for(uint64_t k=1;k<12;k++)if((k*p+1)%12==0)return (k*p+1)/12;die("invalid prime support");return 0;}
static void finite_field(uint64_t k0,size_t count,size_t cols,const char*base,size_t w,size_t h){
 if(!count||count>1000000||!cols||cols>count||k0>83333333332ULL||count>83333333332ULL-k0)die("finite field bounds");
 uint64_t end=12*(k0+count)+11, root=(uint64_t)sqrtl((long double)end);while((root+1)*(root+1)<=end)root++;while(root*root>end)root--;
 unsigned char*support=alloc(root+1);for(uint64_t p=2;p<=root/p;p++)if(!support[p])for(uint64_t q=p*p;q<=root;q+=p)support[q]=1;
 const int residues[4]={1,5,7,11};size_t blocks=count+1;unsigned char*mask=alloc(4*blocks);
 if(k0==0)mask[0]=1; /* 1 is not prime. */
 for(uint64_t s=5;s<=root;s++)if(!support[s]){uint64_t a=inv12(s),km=k0%s;for(int r=0;r<4;r++){uint64_t first=(s-(residues[r]*a)%s+s-km)%s;for(uint64_t j=first;j<blocks;j+=s){uint64_t p=12*(k0+j)+residues[r];if(p!=s)mask[4*j+r]=1;}}}
 free(support);
 /* Original native mask is used directly, not rewritten: both endpoint versions must agree with its small-prime gate. */
 mpz_t n,p,q;mpz_inits(n,p,q,NULL);mpz_set_ui(n,2*k0+1);init_factored_sieve();unsigned char*pair=alloc(2*count);sieve_window(pair,2*count,n);
 size_t rows=(count+cols-1)/cols*4;unsigned char*g=alloc(3*cols*rows);for(size_t a=0;a<cols*rows;a++){g[3*a]=30;g[3*a+1]=20;g[3*a+2]=40;}
 unsigned char*status=alloc(4*blocks);for(size_t j=0;j<blocks*4;j++)status[j]=!mask[j];size_t twin_count=0,prime_count=0;
 for(size_t j=0;j<count;j++){
     for(int corridor=0;corridor<2;corridor++){
         size_t a=4*j+(corridor?3:1),b=corridor?4*(j+1):4*j+2;
         uint64_t pp=12*(k0+j)+(corridor?11:5),qq=pp+2;
         mpz_set_ui(p,pp);mpz_set_ui(q,qq);
         int orig=prefilter_pair(p,q);if(pp>997 && orig==pair[2*j+corridor])die("original sieve disagreement");
         if(!mask[a]&&!mask[b]){if(!orig)die("exact field disagrees with native gate");status[a]=status[b]=2;twin_count++;}
     }
 }
 /* Include the incoming corridor from the preceding block, whose upper endpoint is row 1. */
 if(k0>0&&!mask[0]){uint64_t p0=12*k0-1;int prime=p0>=2;for(uint64_t d=5;prime&&d<=p0/d;d+=2)if(p0%d==0)prime=0;if(prime)status[0]=2;}
 if(k0==0){status[1]=3;status[2]=2;twin_count++;} /* (3,5),(5,7) share 5 once. */
 const unsigned char palette[4][4][3]={
 {{30,20,40},{73,50,160},{28,200,245},{255,245,180}},
 {{30,20,40},{130,20,40},{255,110,40},{255,245,180}},
 {{30,20,40},{35,104,70},{70,255,150},{255,245,180}},
 {{30,20,40},{103,40,150},{238,105,250},{255,245,180}}};
 char file[4096];if(strlen(base)>3500)die("output base too long");snprintf(file,sizeof file,"%s.cells.csv",base);FILE*csv=open_out(file);fputs("block,residue,integer,prime,twin_incident,unique_anchor,native_raw_window_gate,native_endpoint_exempt_gate\n",csv);
 for(size_t j=0;j<count;j++)for(int r=0;r<4;r++){
     size_t a=4*j+r;uint64_t p0=12*(k0+j)+residues[r];prime_count+=!mask[a];int gate=r==1?!pair[j*2]:r==3?!pair[j*2+1]:-1;
     int exempt=-1;if(r==1||r==3){mpz_set_ui(p,p0);mpz_set_ui(q,p0+2);exempt=prefilter_pair(p,q);}
     fprintf(csv,"%"PRIu64",%d,%"PRIu64",%d,%d,%d,%d,%d\n",k0+j,residues[r],p0,!mask[a],status[a]>=2,status[a]==3,gate,exempt);
     size_t rr=4*(j/cols)+r,cc=j%cols;memcpy(g+3*(rr*cols+cc),palette[r][status[a]],3);
 }
 fclose(csv);snprintf(file,sizeof file,"%s.ppm",base);write_ppm(file,g,cols,rows);snprintf(file,sizeof file,"%s.png",base);render(file,g,cols,rows,w,h);snprintf(file,sizeof file,"%s.svg",base);render(file,g,cols,rows,w,h);snprintf(file,sizeof file,"%s.pdf",base);render(file,g,cols,rows,w,h);
 printf("{\"block_start\":%"PRIu64",\"blocks\":%zu,\"rail_order\":[1,5,7,11],\"anchor\":[3,5,7],\"anchor_name\":\"The Bigamist Prime\",\"bigamist_prime\":5,\"prime_cells\":%zu,\"twin_pairs_lower_endpoint_in_window_plus_anchor\":%zu,\"source_cells\":[%zu,%zu],\"raster\":[%zu,%zu],\"exact_finite\":true}\n",k0,count,prime_count,twin_count,cols,rows,w,h);
 free(g);free(status);free(mask);free(pair);mpz_clears(n,p,q,NULL);
}
static void big_window(const char*start,size_t count,size_t cols,const char*base,size_t w,size_t h,int rounds){
 if(!count||count>100000||!cols||cols>count||rounds<1||rounds>100)die("window bounds");
 mpz_t n,p,q;mpz_inits(n,p,q,NULL);if(mpz_set_str(n,start,10)||mpz_cmp_ui(n,168)<0)die("big window needs a decimal center index >=168");
 init_factored_sieve();unsigned char*mask=alloc(count);sieve_window(mask,count,n);size_t rows=(count+cols-1)/cols;unsigned char*g=alloc(3*rows*cols);const unsigned char palette[4][3]={{30,20,40},{140,70,35},{45,250,160},{255,245,180}};for(size_t i=0;i<rows*cols;i++)memcpy(g+3*i,palette[0],3);
 char f[4096];if(strlen(base)>3500)die("output base too long");snprintf(f,sizeof f,"%s.cells.csv",base);FILE*csv=open_out(f);fputs("n,p,q,p_mod12,small_prime_gate,centered_coherence_num,p_class,q_class\n",csv);size_t passed=0,certified=0;
 for(size_t j=0;j<count;j++){mpz_mul_ui(p,n,6);mpz_sub_ui(p,p,1);mpz_add_ui(q,p,2);int pc=-1,qc=-1,coh=coherence_num_centered(p),status=0;if(!mask[j]&&coh==-2){status=1;pc=mpz_probab_prime_p(p,rounds);if(pc)qc=mpz_probab_prime_p(q,rounds);if(pc>0&&qc>0){passed++;status=2;if(pc==2&&qc==2){status=3;certified++;}}}gmp_fprintf(csv,"%Zd,%Zd,%Zd,%lu,%u,%d,%d,%d\n",n,p,q,mpz_fdiv_ui(p,12),!mask[j],coh,pc,qc);memcpy(g+3*j,palette[status],3);mpz_add_ui(n,n,1);}
 fclose(csv);snprintf(f,sizeof f,"%s.ppm",base);write_ppm(f,g,cols,rows);snprintf(f,sizeof f,"%s.png",base);render(f,g,cols,rows,w,h);snprintf(f,sizeof f,"%s.svg",base);render(f,g,cols,rows,w,h);snprintf(f,sizeof f,"%s.pdf",base);render(f,g,cols,rows,w,h);printf("{\"count\":%zu,\"both_passed\":%zu,\"both_gmp_definite\":%zu,\"rounds\":%d}\n",count,passed,certified,rounds);free(mask);free(g);mpz_clears(n,p,q,NULL);
}
int main(int argc,char**argv){if(argc==6&&!strcmp(argv[1],"grid")){size_t nc,nr;unsigned char*g=read_ppm(argv[2],&nc,&nr);render(argv[3],g,nc,nr,u64(argv[4]),u64(argv[5]));free(g);return 0;}if(argc==8&&!strcmp(argv[1],"primes")){finite_field(u64(argv[2]),u64(argv[3]),u64(argv[4]),argv[5],u64(argv[6]),u64(argv[7]));return 0;}if(argc==9&&!strcmp(argv[1],"window")){big_window(argv[2],u64(argv[3]),u64(argv[4]),argv[5],u64(argv[6]),u64(argv[7]),u64(argv[8]));return 0;}if(argc==5&&!strcmp(argv[1],"address")){uint64_t px=u64(argv[2]),L=u64(argv[3]),N=u64(argv[4]);if(!L||!N||px>=L||L<N||L>1000000000ULL)die("coordinate bounds");uint64_t i=address_cell(px,L,N);printf("{\"cell\":%"PRIu64",\"left\":%"PRIu64",\"right\":%"PRIu64"}\n",i,boundary(i,L,N),boundary(i+1,L,N));return 0;}fprintf(stderr,"cracked grid INPUT.ppm OUTPUT.png|svg|pdf WIDTH HEIGHT\ncracked primes FIRST_BLOCK COUNT COLUMNS PREFIX WIDTH HEIGHT\ncracked window FIRST_CENTER COUNT COLUMNS PREFIX WIDTH HEIGHT ROUNDS\ncracked address PIXEL LENGTH CELLS\n");return 1;}
