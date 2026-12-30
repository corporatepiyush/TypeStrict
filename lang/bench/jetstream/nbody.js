const SM = 4*3.141592653589793*3.141592653589793, Y = 365.24;
const body=(x,y,z,vx,vy,vz,m)=>({x,y,z,vx:vx*Y,vy:vy*Y,vz:vz*Y,mass:m*SM});
function start(){const p=[body(4.84143144246472090230e0,-1.16032004402742838500e0,-1.03622044471123090180e-1,1.66007664274403694446e-3,7.69901118419740425324e-3,-6.90460016972063023000e-5,9.54791938424326608983e-4),
body(8.34336671824457987170e0,4.12479856412430479406e0,-4.03523417114321381049e-1,-2.76742510726862411505e-3,4.99852801234917238300e-3,2.30417297573763929095e-5,2.85885980666130812415e-4),
body(1.28943695621391309931e1,-1.51111514016986304500e1,-2.23307578892655732680e-1,2.96460137564761618235e-3,2.37847173959480950905e-3,-2.96589568540237561777e-5,4.36624404335156298864e-5),
body(1.53796971148509165061e1,-2.59193146099879640000e1,1.79258772950371181309e-1,2.68067772490322322440e-3,1.62824170038242295273e-3,-9.51592254519715870000e-5,5.15138902046611451319e-5)];
let x=0,y=0,z=0;for(const b of p){x+=b.vx*b.mass;y+=b.vy*b.mass;z+=b.vz*b.mass;}
return [{x:0,y:0,z:0,vx:-x/SM,vy:-y/SM,vz:-z/SM,mass:SM},...p];}
function adv(bs,dt){for(let i=0;i<bs.length;i++){const a=bs[i];for(let j=i+1;j<bs.length;j++){const b=bs[j];const dx=a.x-b.x,dy=a.y-b.y,dz=a.z-b.z;const d2=dx*dx+dy*dy+dz*dz,mag=dt/(d2*Math.sqrt(d2));a.vx-=dx*b.mass*mag;a.vy-=dy*b.mass*mag;a.vz-=dz*b.mass*mag;b.vx+=dx*a.mass*mag;b.vy+=dy*a.mass*mag;b.vz+=dz*a.mass*mag;}}
for(const b of bs){b.x+=dt*b.vx;b.y+=dt*b.vy;b.z+=dt*b.vz;}}
function energy(bs){let e=0;bs.forEach((b,i)=>{e+=0.5*b.mass*(b.vx*b.vx+b.vy*b.vy+b.vz*b.vz);for(const o of bs.slice(i+1)){const dx=b.x-o.x,dy=b.y-o.y,dz=b.z-o.z;e-=b.mass*o.mass/Math.sqrt(dx*dx+dy*dy+dz*dz);}});return e;}
const bs=start();const a=energy(bs);for(let i=0;i<1000000;i++)adv(bs,0.01);console.log(a.toFixed(9),energy(bs).toFixed(9));
