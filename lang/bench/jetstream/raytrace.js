const v=(x,y,z)=>({x,y,z}),add=(a,b)=>v(a.x+b.x,a.y+b.y,a.z+b.z),sub=(a,b)=>v(a.x-b.x,a.y-b.y,a.z-b.z),scale=(a,k)=>v(a.x*k,a.y*k,a.z*k),dot=(a,b)=>a.x*b.x+a.y*b.y+a.z*b.z,unit=a=>scale(a,1/Math.sqrt(dot(a,a)));
const S=[[v(0,-1004,20),1000,0.6,0.2],[v(-3,0,18),2,0.9,0.3],[v(2,1,22),3,0.4,0.6],[v(0,-2,14),1,0.8,0],[v(5,-2,16),1.5,0.7,0.4]].map(([centre,radius,shade,mirror])=>({centre,radius,shade,mirror}));
const L=unit(v(-1,1,-1)),FAR=1e9;
function dist(s,o,d){const f=sub(o,s.centre),b=dot(f,d),c=dot(f,f)-s.radius*s.radius,u=b*b-c;return u<0?FAR:(-b-Math.sqrt(u)>0.001?-b-Math.sqrt(u):FAR);}
function nearest(o,d){let best=FAR,w=-1;for(let i=0;i<S.length;i++){const t=dist(S[i],o,d);if(t<best){best=t;w=i;}}return[best,w];}
function trace(o,d,depth){const[t,w]=nearest(o,d);if(w<0)return 0.1;const s=S[w],p=add(o,scale(d,t)),n=unit(sub(p,s.centre)),facing=Math.max(dot(n,L),0),sh=nearest(p,L)[1]<=-1,local=s.shade*(0.2+(sh?0.8*facing:0)),bounce=sub(d,scale(n,2*dot(d,n)));return depth<=0||s.mirror===0?local:local*(1-s.mirror)+s.mirror*trace(p,bounce,depth-1);}
let total=0;for(let y=0;y<360;y++)for(let x=0;x<480;x++)total+=trace(v(0,0,0),unit(v((x-240)/360,(180-y)/360,1)),3);console.log(total.toFixed(6));
