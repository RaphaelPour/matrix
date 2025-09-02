package main

const (
	_IOC_NRBITS   = uintptr(8)
	_IOC_TYPEBITS = uintptr(8)
	_IOC_SIZEBITS = uintptr(14)
	_IOC_DIRBITS  = uintptr(2)

	_IOC_NRMASK   = ((1 << _IOC_NRBITS) - 1)
	_IOC_TYPEMASK = ((1 << _IOC_TYPEBITS) - 1)
	_IOC_SIZEMASK = ((1 << _IOC_SIZEBITS) - 1)
	_IOC_DIRMASK  = ((1 << _IOC_DIRBITS) - 1)

	_IOC_NRSHIFT   = uintptr(0)
	_IOC_TYPESHIFT = (_IOC_NRSHIFT + _IOC_NRBITS)
	_IOC_SIZESHIFT = (_IOC_TYPESHIFT + _IOC_TYPEBITS)
	_IOC_DIRSHIFT  = (_IOC_SIZESHIFT + _IOC_SIZEBITS)

	_IOC_NONE  = uintptr(0)
	_IOC_WRITE = uintptr(1)
	_IOC_READ  = uintptr(2)
)

func _IOC(dir, tyype, nr, size uintptr) uintptr {
	return (((dir) << _IOC_DIRSHIFT) |
		((tyype) << _IOC_TYPESHIFT) |
		((nr) << _IOC_NRSHIFT) |
		((size) << _IOC_SIZESHIFT))
}

func _IO(tyype, nr uintptr) uintptr {
	return _IOC(_IOC_NONE, (tyype), (nr), 0)
}
func _IOR(tyype, nr, size uintptr) uintptr {
	return _IOC(_IOC_READ, (tyype), (nr), size)
}
func _IOW(tyype, nr, size uintptr) uintptr {
	return _IOC(_IOC_WRITE, (tyype), (nr), size)
}
func _IOWR(tyype, nr, size uintptr) uintptr {
	return _IOC(_IOC_READ|_IOC_WRITE, (tyype), (nr), size)
}

func _IOC_DIR(nr uintptr) uintptr {
	return (((nr) >> _IOC_DIRSHIFT) & _IOC_DIRMASK)
}
func _IOC_TYPE(nr uintptr) uintptr {
	return (((nr) >> _IOC_TYPESHIFT) & _IOC_TYPEMASK)
}
func _IOC_NR(nr uintptr) uintptr {
	return (((nr) >> _IOC_NRSHIFT) & _IOC_NRMASK)
}
func _IOC_SIZE(nr uintptr) uintptr {
	return (((nr) >> _IOC_SIZESHIFT) & _IOC_SIZEMASK)
}

func IOC_IN() uintptr {
	return (_IOC_WRITE << _IOC_DIRSHIFT)
}
func IOC_OUT() uintptr {
	return (_IOC_READ << _IOC_DIRSHIFT)
}
func IOC_INOUT() uintptr {
	return ((_IOC_WRITE | _IOC_READ) << _IOC_DIRSHIFT)
}
func IOCSIZE_MASK() uintptr {
	return (_IOC_SIZEMASK << _IOC_SIZESHIFT)
}
func IOCSIZE_SHIFT() uintptr {
	return (_IOC_SIZESHIFT)
}
