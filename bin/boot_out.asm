org 0x100000 ; assume running at 1MB in guest
bits 16

start:
		mov al, "!"
		mov dx, 0x3f8
		call put_char
halt:
		hlt
		jmp halt
put_char:
		out dx, al
		ret

times 510 - ($-$$) db 0
dw 0xAA55 ; boot signature if boot sector (if you load as bootsector)
