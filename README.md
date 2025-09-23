# Matrix

<p align="center">
<img width="549" height="500" alt="image" src="https://github.com/user-attachments/assets/e05f1ec2-6652-4f1d-b8ff-0fa0faaf7f28" />
</p>


Hypervisor based on KVM to dive into virtual realities written in Go. The full journey can be discoverd in [this blog post](https://evilcookie.de/lets-build-a-hypervisor-with-kvm.html).

## :rocket: Getting started

Run a bootable image directly:
```
> task bin
> ./matrix bin/boot_hlt.bin
time=2025-06-26T13:00:30.430+02:00 level=INFO source=/home/rpour/dev/matrix/main.go:33 msg=matrix args="[./matrix bin/boot_hlt.bin]" go.version=go1.24.0 module=(devel)
time=2025-06-26T13:00:30.431+02:00 level=INFO source=/home/rpour/dev/matrix/kvm.go:206 msg="kvm exit: guest halted" exit-reason=KVM_EXIT_HLT
```

Start the interactive shell:

```
> make
> ./matrix
time=2025-09-02T08:01:00.369+02:00 level=INFO source=/home/rpour/dev/matrix/main.go:33 msg=matrix args=[./matrix] go.version=go1.25.0 module=v0.0.0-20250902055440-8a7feb79eda9+dirty
boot_out.bin> ?
__ help __
regs .[field][.field...] .... query registers
sregs .[field][.field...] ... query segment registers
[r]un  ...................... run forever
[s]tep ...................... run until next kvm exit
[k]vm  ...................... dump kvm struct
[d]ump ...................... dump dissassembled bootloader
[l]oad <path> ............... load image
?,help ...................... show help
[q]uit ...................... quit
boot_out.bin> s
time=2025-09-02T08:01:12.923+02:00 level=DEBUG source=/home/rpour/dev/matrix/kvm.go:179 msg="kvm exit: io" exit-reason=KVM_EXIT_IO port=0x03f8 size=1 count=1 output=true
time=2025-09-02T08:01:12.923+02:00 level=DEBUG source=/home/rpour/dev/matrix/kvm.go:201 msg="guest output" exit-reason=KVM_EXIT_IO output=!
boot_out.bin> d
01 org 0x100000 ; assume running at 1MB in guest
02 bits 16
03
04 start:
05 		mov al, "!"
06 		mov dx, 0x3f8
07 		call put_char
08 halt:
09 		hlt
10 		jmp halt
11 put_char:
12 		out dx, al
13 		ret
14
15 times 510 - ($-$$) db 0
16 dw 0xAA55 ; boot signature if boot sector (if you load as bootsector)
17
boot_out.bin> regs .
main.KVMRegs{RAX:0x21, RBX:0x2, RCX:0x0, RDX:0x3f8, RSI:0x0, RDI:0x0, RSP:0xfffa, RBP:0x0, R8:0x0, R9:0x0, R10:0x0, R11:0x0, R12:0x0, R13:0x0, R14:0x0, R15:0x0, RIP:0x9, RFlags:0x2}
boot_out.bin> sregs .CS.Base
0x0
```
