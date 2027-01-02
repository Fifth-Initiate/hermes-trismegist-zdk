from PIL import Image
from fractions import Fraction
from pathlib import Path
import csv,json,hashlib
P=Path(__file__).with_name('Prime-Harmonic-Spectrograph.png')
data=P.read_bytes();im=Image.open(P).convert('RGB');w,h=im.size;pix=im.load();middle=h//2
breaks=[0]+[x for x in range(1,w) if pix[x,middle]!=pix[x-1,middle]]+[w]
n=len(breaks)-1;base=pix[0,599];assert (w,h,n,base)==(800,600,128,(30,20,40));assert breaks==[(25*i+3)//4 for i in range(129)]
records=[]
for i,(a,b) in enumerate(zip(breaks,breaks[1:])):
 x=(a+b-1)//2;channels=[]
 for c,k in enumerate(base):
  lower=Fraction(0);upper=None
  for y in range(50,301):
   p=pix[x,y][c];lower=max(lower,Fraction(300*(p-k),y))
   if p<255:
    q=Fraction(300*(p+1-k),y);upper=q if upper is None else min(q,upper)
  assert upper is None or lower<upper
  channels.append({'lower_closed':str(lower),'upper_open':str(upper) if upper is not None else None})
 records.append({'band':i,'x0':a,'x1_exclusive':b,'width':b-a,'midpoint_x':x,'rgb_at_axis':pix[x,middle],'gain_intervals':channels})
count=0
for r in records:
 for y in range(50,551):
  u=min(y,h-y);rgb=tuple(min(255,k+int(Fraction(z['lower_closed'])*u/300)) for k,z in zip(base,r['gain_intervals']))
  for x in range(r['x0'],r['x1_exclusive']):
   assert pix[x,y]==rgb,(x,y,pix[x,y],rgb);count+=1
assert count==400800
result={'source_file':P.name,'source_sha256':hashlib.sha256(data).hexdigest(),'dimensions':[w,h],'axis_y':middle,'baseline_rgb':base,'band_count':n,'boundary_formula':'ceil(25 i/4), 0<=i<=128','tetrads':32,'verified_pixel_domain':{'x':[0,799],'y':[50,550]},'exact_pixels':count,'field_formula':'min(255, baseline_c + floor(g_ic min(y,600-y)/300))','gain_domain':'rational interval per channel; lower closed, upper open; no unique original gain inferred from quantized pixels','bands':records}
P.with_name('source-geometry.json').write_text(json.dumps(result,indent=2)+'\n')
with P.with_name('source-geometry.csv').open('w',newline='') as f:
 cw=csv.writer(f);cw.writerow(['band','x0','x1_exclusive','width','R_axis','G_axis','B_axis','R_gain_lower','R_gain_upper','G_gain_lower','G_gain_upper','B_gain_lower','B_gain_upper'])
 for r in records:cw.writerow([r['band'],r['x0'],r['x1_exclusive'],r['width'],*r['rgb_at_axis'],*[x for g in r['gain_intervals'] for x in g.values()]])
print(result['source_sha256'], count)
