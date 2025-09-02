package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"syscall"
	"unsafe"

	"github.com/RaphaelPour/matrix/internal"
)

// https://ruach.github.io/posts/QEMU-KVM-ADDRESS-SPACE/

// Guest Parameters
const (
	GUEST_MEMORY = 0x100000 // 1Mib
	BIOS_ADDR    = 0x100000 // default bios lookup addr
)

var (
	//go:embed bin/boot_out.bin
	boot_out []byte
)

type KVM struct {
	fd           uintptr
	vmFd         uintptr
	vcpuFd       uintptr
	kvmRun       []byte
	guestMemory  []byte
	memoryRegion *KVMUserspaceMemoryRegion
}

func NewKVM(image []byte) (*KVM, error) {
	fd, err := syscall.Open("/dev/kvm", os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}

	kvm := &KVM{fd: uintptr(fd)}

	// check for stable kvm abi, needs to be >=12

	kvmVersion, _, err := kvm.IOCtlSys(KVM_GET_API_VERSION, 0)
	if err != nil {
		return nil, fmt.Errorf(
			"errror getting kvm api version: %w",
			err,
		)
	}

	if kvmVersion != KVM_VERSION {
		return nil, fmt.Errorf(
			"kvm version %d is too old, need %d or newer",
			kvmVersion,
			KVM_VERSION,
		)
	}

	// create vm
	fd2, _, err := kvm.IOCtlSys(KVM_CREATE_VM, 0)
	if err != nil {
		return nil, err
	}

	kvm.vmFd = fd2

	// create vcpu
	fd3, _, err := kvm.IOCtlVM(KVM_CREATE_VCPU, 0)
	if err != nil {
		return nil, err
	}
	kvm.vcpuFd = fd3

	// map kvmrun into user-space memory
	kvmRunSize, _, err := kvm.IOCtlSys(KVM_GET_VCPU_MMAP_SIZE, 0)
	if err != nil {
		return nil, err
	}

	kvm.kvmRun, err = syscall.Mmap(
		int(kvm.vcpuFd),
		0,
		int(kvmRunSize),
		syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_SHARED,
	)
	if err != nil {
		return nil, err
	}

	// allocate guest memory
	kvm.guestMemory, err = syscall.Mmap(
		-1, // ignored because of MAP_ANONYMOUS
		0,
		GUEST_MEMORY,
		syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_ANONYMOUS|syscall.MAP_PRIVATE,
	)
	if err != nil {
		return nil, err
	}

	// copy embeded image
	copy(kvm.guestMemory, image)

	kvm.memoryRegion = &KVMUserspaceMemoryRegion{
		Slot:          0,
		Flags:         0,
		GuestPhysAddr: 0,
		MemorySize:    uint64(GUEST_MEMORY),
		UserspaceAddr: uint64(uintptr(unsafe.Pointer(&kvm.guestMemory[0]))),
	}
	_, _, err = kvm.IOCtlVM(KVM_SET_USER_MEMORY_REGION, uintptr(unsafe.Pointer(kvm.memoryRegion)))
	if err != nil {
		return nil, fmt.Errorf("KVM_SET_USER_MEMORY_REGION: %w", err)
	}

	registers := KVMRegs{
		RIP:    BIOS_ADDR,
		RAX:    2,
		RBX:    2,
		RFlags: 0x2,
	}
	_, _, err = kvm.IOCtlVCPU(KVM_SET_REGS, uintptr(unsafe.Pointer(&registers)))
	if err != nil {
		return nil, fmt.Errorf("KVM_SET_REGS: %w", err)
	}

	// get initial state of regs
	var sregs KVMSRegs
	if _, _, err := kvm.IOCtlVCPU(KVM_GET_SREGS, uintptr(unsafe.Pointer(&sregs))); err != nil {
		return nil, fmt.Errorf("KVM_GET_SREGS: %w", err)
	}

	sregs.CS.Base = 0
	sregs.CS.Selector = 0

	_, _, err = kvm.IOCtlVCPU(KVM_SET_SREGS, uintptr(unsafe.Pointer(&sregs)))
	if err != nil {
		return nil, fmt.Errorf("KVM_SET_REGS: %w", err)
	}

	return kvm, nil
}

func (k KVM) SRegs() (*KVMSRegs, error) {
	sregs := new(KVMSRegs)
	if _, _, err := k.IOCtlVCPU(KVM_GET_SREGS, uintptr(unsafe.Pointer(sregs))); err != nil {
		return nil, fmt.Errorf("KVM_GET_SREGS: %w", err)
	}
	return sregs, nil
}

func (k KVM) Regs() (*KVMRegs, error) {
	regs := new(KVMRegs)
	if _, _, err := k.IOCtlVCPU(KVM_GET_REGS, uintptr(unsafe.Pointer(regs))); err != nil {
		return nil, fmt.Errorf("KVM_GET_REGS: %w", err)
	}
	return regs, nil
}

func (k *KVM) RunStep(ctx context.Context) (error, bool) {
	logger := internal.LoggerFromContext(ctx)

	_, _, err := k.IOCtlVCPU(KVM_RUN, 0)
	if err != nil {
		logger.Error("KVM_RUN failed", internal.Error(err))
		return fmt.Errorf("KVM_RUN: %w", err), false
	}
	logger = logger.With(slog.String("exit-reason", k.ExitReasonString()))
	switch k.ExitReason() {
	case KVM_EXIT_IO:
		ioDetails := (*KVMExitIO)(unsafe.Pointer(&k.kvmRun[KVM_RUN_EXIT_DETAILS_OFFSET]))
		logger.Debug(
			"kvm exit: io",
			slog.String("port", fmt.Sprintf("0x%04x", ioDetails.Port)),
			slog.Uint64("size", uint64(ioDetails.Size)),
			slog.Uint64("count", uint64(ioDetails.Count)),
			slog.Bool("output", ioDetails.IsOut()),
		)
		/*
			if ioDetails.IsIn() {
				fmt.Println("IN")
			} else {
				fmt.Println("OUT")
			}
			fmt.Printf("Port: %d 0x%x 0b%b\n", ioDetails.Port, ioDetails.Port, ioDetails.Port)
			fmt.Printf("Size: %d\n", ioDetails.Size)
			fmt.Printf("Count: %d\n", ioDetails.Count)
			fmt.Printf("DataOffset: %d\n", ioDetails.DataOffset)
		*/
		// handle IO
		if ioDetails.IsOut() && ioDetails.Size == 1 && ioDetails.Port == 0x3f8 && ioDetails.Count == 1 {
			for _, ch := range k.kvmRun[ioDetails.DataOffset : ioDetails.DataOffset+uint64(ioDetails.Count)] {
				//fmt.Printf("%s", *(*rune)(unsafe.Pointer(&k.kvmRun[ioDetails.DataOffset])))
				logger.Debug("guest output", slog.String("output", string(ch)))
			}
		}
		return nil, true
	case KVM_EXIT_HLT: // hlt asm command was called
		logger.Info("kvm exit: guest halted")
		return nil, false
	case KVM_EXIT_SHUTDOWN:
		logger.Info("kvm exit: guest shut down") // XXX: how can a guest trigger this?
		return nil, false
	case KVM_EXIT_INTERNAL_ERROR:
		details := *(*KVMExitInternalError)(unsafe.Pointer(&k.kvmRun[KVM_RUN_EXIT_DETAILS_OFFSET]))
		logger.Error(
			"kvm exit: internal error",
			slog.String("suberror", fmt.Sprintf("%x", details.SubError)),
			slog.String("data", fmt.Sprintf("%q", details.Data[:details.NData])),
		)
		return fmt.Errorf("internal error"), false
	default:
		logger.Info("kvm exit: unknown exit reason")
		return fmt.Errorf("unknown exit reason %s (%d)", k.ExitReasonString(), k.ExitReason()), false
	}
	return nil, true
}

func (k *KVM) Run(ctx context.Context) error {
	for {
		if err, cont := k.RunStep(ctx); err != nil || !cont {
			return err
		}
	}
}

func (k *KVM) Close() error {
	var errList error
	if err := syscall.Munmap(k.kvmRun); err != nil {
		errList = errors.Join(errList, err)
	}

	if err := syscall.Close(int(k.fd)); err != nil {
		errList = errors.Join(errList, err)
	}

	return errList
}

func (k KVM) String() string {
	return fmt.Sprintf(
		"sys-fd=%d\nvm-fd=%d\nvcpu-fd=%d\nkvm-run-size=%d\nexit-reason=%s\nguest-memory-mib=%d",
		k.fd, k.vmFd, k.vcpuFd, len(k.kvmRun), k.ExitReasonString(), len(k.guestMemory)/1024/1024,
	)
}

func (k KVM) ExitReason() uint32 {
	return *(*uint32)(unsafe.Pointer(&k.kvmRun[KVM_RUN_EXIT_REASON_OFFSET]))
}

func (k KVM) ExitReasonString() string {
	return exitReasonStrings[k.ExitReason()]
}

func (k KVM) IOCtlSys(command, arg uintptr) (uintptr, uintptr, error) {
	return k.ioctl(k.fd, command, arg)
}

func (k KVM) IOCtlVM(command, arg uintptr) (uintptr, uintptr, error) {
	return k.ioctl(k.vmFd, command, arg)
}

func (k KVM) IOCtlVCPU(command, arg uintptr) (uintptr, uintptr, error) {
	return k.ioctl(k.vcpuFd, command, arg)
}

func (k KVM) ioctl(fd uintptr, command, arg uintptr) (uintptr, uintptr, error) {
	r1, r2, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, command, arg)
	if errno != 0 {
		return 0, 0, fmt.Errorf("ioctl failed (%d)", errno)
	}

	return r1, r2, nil
}
