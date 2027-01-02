from pathlib import Path
from machine import *
from reportlab.pdfgen import canvas
from reportlab.lib.units import mm
from reportlab.lib.pagesizes import A4
from collections import Counter
# 2019 v2 Table II, one line per creature type, in the paper's order.
rows={
1:[(18,'W',0),(5,'G',0),(18,'W',0),(1,'G',0),(4,'W',0),(8,'G',0),(10,'G',0),(6,'W',0),(6,'G',0),(9,'W',0),(12,'W',1),(9,'W',1),(2,'W',1),(15,'G',0),(16,'W',0),(17,'G',1),(19,'B',0),(3,'G',0)],
2:[(3,'G',0),(3,'G',0),(2,'W',0),(5,'G',0),(1,'W',0),(11,'G',1),(8,'G',0),(7,'W',0),(10,'G',0),(7,'W',0),(6,'G',1),(10,'G',0),(15,'G',0),(15,'G',0),(14,'W',0),(18,'G',0),(18,'W',1),(13,'W',0)]}
deck=[]
def add(text,label):
    h=encode(text.upper());assert decode(h).strip()==text.upper().strip()
    deck.append({'id':len(deck)+1,'label':label,'holes':h})
for state,rs in rows.items():
    for read,(write,colour,tap) in enumerate(rs,1):
        k='X' if tap else 'R';name='Xathrid Necromancer' if tap else 'Rotlung Reanimator'
        add(f'T{state}{read:02}{write:02}{colour}{tap}{k} {name} {NAMES[read]} {NAMES[write]}',f'Q{state} / {NAMES[read]} -> {NAMES[write]} / {colour} / '+('change' if tap else 'same'))
assert Counter(decode(d['holes'])[8] for d in deck)=={'R':29,'X':7}
for code,name in [('I','Infest'),('B','Cleansing Beam'),('V','Coalition Victory'),('S','Soul Snuffers')]:add('C'+code+' '+name,name)
add('EG2003 LHURGOYF CEPHALID','Green Lhurgoyf / left extension')
add('EW2103 RAT CEPHALID','White Rat / right extension')
Path('program.deck.json').write_text(json.dumps(deck,indent=2))
# Fixed-width original paper deck list, emitted as 60 physical punch cards.
inventory=[(4,'Ancient Tomb'),(4,'Lotus Petal'),(4,'Grim Monolith'),(4,'Power Artifact'),(4,'Gemstone Array'),(4,'Staff of Domination'),(1,'Memnarch'),(1,'Stolen Identity'),(1,'Artificial Evolution'),(1,'Olivia Voldaren'),(1,'Glamerdye'),(1,'Prismatic Lace'),(1,'Donate'),(1,'Reality Ripple'),(1,'Rotlung Reanimator'),(1,'Cloak of Invisibility'),(1,'Infest'),(1,'Cleansing Beam'),(1,'Soul Snuffers'),(1,'Illusory Gains'),(1,'Privileged Position'),(1,'Steely Resolve'),(1,'Vigor'),(1,'Fungus Sliver'),(1,'Dread of Night'),(1,'Wild Evocation'),(1,'Wheel of Sun and Moon'),(1,'Shared Triumph'),(1,'Xathrid Necromancer'),(1,'Mesmeric Orb'),(1,'Coalition Victory'),(1,'Prismatic Omen'),(1,'Choke'),(1,'Recycle'),(1,'Blazing Archon'),(1,'Djinn Illuminatus'),(1,'Reito Lantern'),(1,'Claws of Gix'),(1,'Riptide Replicator'),(1,'Capsize'),(1,'Karn Liberated'),(1,'Fathom Feeder')]
assert sum(n for n,_ in inventory)==60
physical=[]
for n,name in inventory:
    for copy in range(1,n+1):physical.append({'id':len(physical)+1,'label':name+' '+str(copy)+'/'+str(n),'holes':encode(f'D{len(physical)+1:02} {name.upper()}')})
Path('setup.deck.json').write_text(json.dumps(physical,indent=2))
def pdf(cards,path,heading):
    c=canvas.Canvas(path,pagesize=A4)
    W,H=A4
    for i,d in enumerate(cards):
        if i%3==0:
            c.setFont('Helvetica-Bold',12);c.drawString(11*mm,H-9*mm,heading)
        # 80-column / 12-row printable card; 186 x 82 mm, 3 cards per A4.
        x=12*mm;y=H-(17+(i%3)*90+82)*mm;w=186*mm;h=82*mm
        c.setLineWidth(.5);c.rect(x,y,w,h)
        c.setFont('Helvetica-Bold',9);c.drawString(x+4*mm,y+74*mm,f"{d['id']:02}  {d['label']}")
        s=decode(d['holes'])
        c.setFont('Courier',5.5);c.drawString(x+4*mm,y+68*mm,s.rstrip())
        cw=2.15*mm;rh=3.8*mm;ox=x+12*mm;oy=y+61*mm
        c.setFont('Helvetica',4)
        for col in range(80):
            if col%5==0:c.drawCentredString(ox+col*cw,oy+4*mm,str(col+1))
        for j,r in enumerate(ROWS):
            yy=oy-j*rh;c.setFont('Helvetica',6);c.drawRightString(ox-2*mm,yy-1,r)
            for col,bit in enumerate(d['holes'][j]):
                xx=ox+col*cw
                if bit=='1':c.setFillColorRGB(0,0,0);c.rect(xx-.65*mm,yy-1.15*mm,1.3*mm,2.3*mm,stroke=0,fill=1)
                else:c.setStrokeColorRGB(.83,.83,.83);c.rect(xx-.65*mm,yy-1.15*mm,1.3*mm,2.3*mm,stroke=1,fill=0)
        c.setFillColorRGB(0,0,0);c.setStrokeColorRGB(0,0,0);c.setFont('Helvetica',7);c.drawString(x+4*mm,y+5*mm,'Black cells = punch; gray outlines = retain. Print 100% scale.')
        if i%3==2 or i==len(cards)-1:c.showPage()
    c.save()
pdf(deck,'program-cards.pdf','PROGRAM DECK / TABLE II + CLOCK + BOUNDARIES')
pdf(physical,'setup-cards.pdf','SETUP DECK / TABLE III / 60 CARDS')
print('36 controller cards + 4 clock + 2 boundaries; 60 physical setup cards')
