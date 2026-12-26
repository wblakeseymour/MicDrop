// SPDX-License-Identifier: MPL-2.0
// Independent reference. Integer-only amplitude and packet arithmetic.
// Feed this program no audio. It synthesizes its own test cases.
I64 Quantize(I64 numerator,I64 denominator) {
    I64 sign=1;
    if (numerator<0) {sign=-1; numerator=-numerator;}
    I64 q=(2*numerator+denominator)/(2*denominator);
    q*=sign;
    if (q>32767) return 32767;
    if (q< -32768) return -32768;
    return q;
}
U0 CheckSamples() {
    I64 n,bits,k,v,den;
    for (n=-32768;n<32768;n++) "sample %d\n",n;
    for (n=-65538;n<=65538;n++) "half %d\n",Quantize(n,2);
    for (bits=2;bits<=24;bits++) {
        den=1<<(bits-1);
        for (k=0;k<513;k++) {
            v=k*(2*den-1)/512-den;
            "packed %d %d %d\n",bits,v,Quantize(v*32768,den);
        }
    }
}
// Four 480-frame packets. Each packet can be contiguous, early, late, or untimed.
// Only adjacent packets with a timestamp can be compared.
U0 CheckTimes() {
    I64 seq,i,type,pos,last,valid,have,err,gaps,back,jumps,delta,events;
    for (seq=0;seq<256;seq++) {
        valid=0; have=0; err=0; gaps=0; back=0; jumps=0; last=0; events=0;
        for (i=0;i<4;i++) {
            type=(seq>>(2*i))&3;
            pos=480*(1+i);
            if(type==1) pos-=120;
            if(type==2) pos+=120;
            if(type==3) {err++;have=0;events+=4<<(i*3);}
            else {
                if(have) {
                    delta=pos-last-480;
                    if(delta!=0) {jumps++;events+=1<<(i*3);}
                    if(delta>0) gaps+=delta;
                    if(delta<0) back++;
                }
                valid++;
                last=pos;
                have=1;
            }
        }
        "timing %d %d %d %d %d %d %d\n",seq,valid,err,gaps,back,jumps,events;
    }
}
// H is a PulseAudio hole, P a packet with data. Count flagged packets only.
// Startup is reported separately. Adjacent holes describe one interruption.
U0 CheckHoles() {
    I64 seq,i,seen,start,jumps,hole;
    for (seq=0;seq<64;seq++) {
        seen=0;start=0;jumps=0;hole=0;
        for (i=0;i<6;i++) {
            if(seq & (1<<i)) hole=1;
            else {
                if(hole) {
                    if(seen) jumps++;
                    else start=1;
                }
                seen++;
                hole=0;
            }
        }
        "holes %d %d %d %d\n",seq,seen,start,jumps;
    }
}
CheckSamples();
CheckTimes();
CheckHoles();
