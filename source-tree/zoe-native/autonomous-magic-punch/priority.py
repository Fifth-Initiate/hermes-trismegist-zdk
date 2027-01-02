"""MTG Comprehensive Rules 117.3-4, 405.2-5, 603.3b adapted to dialogue.
Typed data/effects only. Participants are logical seats, not authentication.
No user action is inferred from silence. No native card rule is changed.
"""
class Dialogue:
    def __init__(self,seats,active):
        if not isinstance(seats,list) or len(seats)<2 or len(seats)>64 or any(type(s)!=str or not s or len(s)>128 for s in seats) or len(set(seats))!=len(seats):
            raise ValueError("2..64 distinct logical participant names")
        if active not in seats:raise ValueError("active participant must be named")
        self.seats=tuple(seats);self.active=self.seats.index(active);self.priority=self.active
        self.stack=[];self.passed=0;self.turn=0;self.next_id=0;self.events=[]
    def record(self,event,**data):
        self.events.append(dict(event=event,**data))
    def snapshot(self):
        return {"seats":list(self.seats),"active":self.seats[self.active],"priority":self.seats[self.priority],
                "turn":self.turn,"consecutive_passes":self.passed,
                "stack":[dict(x) for x in self.stack],"events":[dict(e) for e in self.events]}
    def ask(self,actor):
        if actor!=self.seats[self.priority]:raise ValueError("participant does not hold priority")
    def put(self,actor,kind,payload=None,target=None):
        if len(self.stack)>=256:raise ValueError("host stack storage exhausted")
        if kind=="message":
            if not isinstance(payload,str) or not payload or len(payload)>8192:raise ValueError("message data required")
        elif kind=="advance":
            if payload is not None:raise ValueError("advance is one existing colony generation")
        elif kind=="counter":
            if type(target)!=int or not any(x["id"]==target for x in self.stack):raise ValueError("counter requires existing stack object")
        else:raise ValueError("unknown typed interaction")
        x={"id":self.next_id,"actor":actor,"kind":kind,"payload":payload,"target":target}
        self.next_id+=1;self.stack.append(x);self.record("placed",object=dict(x))
        self.passed=0
        return x
    def push(self,actor,kind,payload=None,target=None):
        self.ask(actor);self.put(actor,kind,payload,target)
        # 117.3c: priority stays with the actor until explicitly passed.
        return self.snapshot()
    def trigger(self,groups):
        # 603.3b: controller-supplied within-group order retained; normal
        # triggers first, triggers on putting abilities on stack second.
        if not isinstance(groups,list):raise ValueError("trigger groups required")
        if len(groups)+len(self.stack)>256:raise ValueError("host stack storage exhausted")
        order=self.seats[self.active:]+self.seats[:self.active]
        for g in groups:
            if not isinstance(g,dict) or g.get("actor") not in self.seats or type(g.get("stack_trigger",False))!=bool or not isinstance(g.get("message"),str) or not 0<len(g["message"])<=8192:
                raise ValueError("invalid trigger data")
        for stack_trigger in (False,True):
            for actor in order:
                for g in groups:
                    if g["actor"]==actor and g.get("stack_trigger",False)==stack_trigger:
                        self.put(actor,"message",g["message"])
        return self.snapshot()
    def pass_(self,actor,advance):
        self.ask(actor);self.passed+=1;self.record("pass",actor=actor)
        if self.passed<len(self.seats):
            self.priority=(self.priority+1)%len(self.seats)
            return self.snapshot()
        self.passed=0
        if not self.stack:
            # An empty stack closes this dialogue window. A new dialogue
            # turn starts with the next seat; no fictitious Magic combat phase.
            self.active=(self.active+1)%len(self.seats);self.turn+=1
            self.priority=self.active;self.record("window_closed",next_active=self.seats[self.active])
            return self.snapshot()
        x=self.stack.pop()
        if x["kind"]=="counter":
            target=next((y for y in self.stack if y["id"]==x["target"]),None)
            if target is not None:
                self.stack.remove(target);self.record("countered",object=target,by=x["id"])
                self.record("resolved",object=x,result={"countered":target["id"]})
            else:self.record("invalid_target",object=x)
        elif x["kind"]=="advance":
            result=advance()
            self.record("resolved",object=x,result=result)
        else:self.record("resolved",object=x,result=x["payload"])
        self.priority=self.active
        return self.snapshot()
