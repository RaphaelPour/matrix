org 0x100000     ; assume running at 1MB in guest

SECTION .data
msg: db "This is my quest, to follow that storm!",10,0
len: equ $-msg

SECTION .text
    global start
start:
    mov dx, 0x3f8
    mov si, msg
loop:
    lodsb
    or al,al
    jz end
    out dx, al
    jmp loop
end:
    hlt

times 510 - ($-$$) db 0
dw 0xAA55                ; boot signature if boot sector (if you load as bootsector)
