// The classic scheduler, mutating objects, run 20 times as the other side does.
const IDLE=0,WORKER=1,HA=2,HB=3,DA=4,DB=5,KDEV=0,KWORK=1,DATA=4;
let q,h,blocks,cur,curId,list;
class Packet{constructor(link,id,kind){this.link=link;this.id=id;this.kind=kind;this.a1=0;this.a2=new Array(DATA).fill(0);}
addTo(queue){this.link=null;if(queue==null)return this;let p,next=queue;while((p=next.link)!=null)next=p;next.link=this;return queue;}}
class Tcb{constructor(link,id,pri,queue,task){this.link=link;this.id=id;this.pri=pri;this.queue=queue;this.task=task;this.pending=queue!=null;this.waiting=true;this.held=false;}
run(){let packet=null;if(this.waiting&&this.pending&&!this.held){packet=this.queue;this.queue=packet.link;this.pending=this.queue!=null;this.waiting=false;}return this.task.run(packet);}
checkPriorityAdd(task,packet){if(this.queue==null){this.queue=packet;this.pending=true;if(this.pri>task.pri)return this;}else this.queue=packet.addTo(this.queue);return task;}}
const hold=()=>{h++;cur.held=true;return cur.link;};
const release=id=>{const t=blocks[id];t.held=false;return t.pri>cur.pri?t:cur;};
const suspend=()=>{cur.waiting=true;return cur;};
const queue=p=>{const t=blocks[p.id];if(t==null)return t;q++;p.link=null;p.id=curId;return t.checkPriorityAdd(cur,p);};
class Idle{constructor(v1,count){this.v1=v1;this.count=count;}run(){this.count--;if(this.count==0)return hold();if((this.v1&1)==0){this.v1>>=1;return release(DA);}this.v1=(this.v1>>1)^0xD008;return release(DB);}}
class Worker{constructor(){this.v1=HA;this.v2=0;}run(p){if(p==null)return suspend();this.v1=this.v1==HA?HB:HA;p.id=this.v1;p.a1=0;for(let i=0;i<DATA;i++){this.v2++;if(this.v2>26)this.v2=1;p.a2[i]=this.v2;}return queue(p);}}
class Handler{constructor(){this.v1=null;this.v2=null;}run(p){if(p!=null){if(p.kind==KWORK)this.v1=p.addTo(this.v1);else this.v2=p.addTo(this.v2);}
if(this.v1!=null){const count=this.v1.a1;let v;if(count<DATA){if(this.v2!=null){v=this.v2;this.v2=this.v2.link;v.a1=this.v1.a2[count];this.v1.a1=count+1;return queue(v);}}else{v=this.v1;this.v1=this.v1.link;return queue(v);}}return suspend();}}
class Device{constructor(){this.v1=null;}run(p){if(p==null){if(this.v1==null)return suspend();const v=this.v1;this.v1=null;return queue(v);}this.v1=p;return hold();}}
function sim(count){q=0;h=0;blocks=[];list=null;const add=(id,pri,queue,task,waiting)=>{list=new Tcb(list,id,pri,queue,task);list.waiting=waiting;blocks[id]=list;};
add(IDLE,0,null,new Idle(1,count),false);
let p=new Packet(null,WORKER,KWORK);p=new Packet(p,WORKER,KWORK);add(WORKER,1000,p,new Worker(),true);
p=new Packet(null,DA,KDEV);p=new Packet(p,DA,KDEV);p=new Packet(p,DA,KDEV);add(HA,2000,p,new Handler(),true);
p=new Packet(null,DB,KDEV);p=new Packet(p,DB,KDEV);p=new Packet(p,DB,KDEV);add(HB,3000,p,new Handler(),true);
add(DA,4000,null,new Device(),true);add(DB,5000,null,new Device(),true);
cur=list;while(cur!=null){if(cur.held||(!cur.pending&&cur.waiting))cur=cur.link;else{curId=cur.id;cur=cur.run();}}return q+" "+h;}
let out;for(let i=0;i<20;i++)out=sim(10000);console.log(out);
