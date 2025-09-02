org 0x100000     ; assume running at 1MB in guest

; Counts from 0 to 10 and prints out all numbers
; as ASCII chars

SECTION .text
    global start
start:
    mov dx, 0x3f8
		xor cx, cx
loop:
		cmp cx, 26
		je end
		mov al, cl
		add al, 'a'
    out dx, al
		inc cx
    jmp loop
end:
    hlt
		jmp end

times 510 - ($-$$) db 0
dw 0xAA55                ; boot signature if boot sector (if you load as bootsector)
