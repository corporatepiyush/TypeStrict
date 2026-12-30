const n=11;function safe(q,c){for(let i=0;i<q.length;i++){if(q[i]===c||Math.abs(q[i]-c)===q.length-i)return false;}return true;}
function place(q){if(q.length===n)return 1;let t=0;for(let c=0;c<n;c++)if(safe(q,c))t+=place([...q,c]);return t;}
console.log(String(place([])));
