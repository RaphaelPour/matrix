org 0x100000     ; assume running at 1MB in guest

start:
    mov al, 0xFF
    in al, 0x80         ; access IO port 0x80 - commonly used debug port (POST code port)
    jmp $

times 510 - ($-$$) db 0
dw 0xAA55                ; boot signature if boot sector (if you load as bootsector)
