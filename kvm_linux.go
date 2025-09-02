package main

import "unsafe"

const (
	// stable kvm abi version
	KVM_VERSION = 12

	// kvm_run offsets
	KVM_RUN_EXIT_REASON_OFFSET  = 0x08
	KVM_RUN_EXIT_DETAILS_OFFSET = 32

	// struct constants
	KVM_NR_INTERRUPTS = 256
)

// KVM Structs (linux/kvm.h)
type KVMUserspaceMemoryRegion struct {
	Slot          uint32
	Flags         uint32
	GuestPhysAddr uint64
	MemorySize    uint64 /* bytes */
	UserspaceAddr uint64 /* start of the userspace allocated memory */
}

// KVM Structs (asm/kvm.h)
type KVMRegs struct {
	RAX, RBX, RCX, RDX uint64
	RSI, RDI, RSP, RBP uint64
	R8, R9, R10, R11   uint64
	R12, R13, R14, R15 uint64
	RIP, RFlags        uint64
}

// needed for sregs
type KVMSegment struct {
	Base                           uint64
	Limit                          uint32
	Selector                       uint16
	Tyype                          uint8
	Present, DPL, DB, S, L, G, AVL uint8
	Unusable                       uint8
	_                              uint8 // padding
}

// needed for sregs
type KVMDTable struct {
	Base  uint64
	Limit uint16
	_     [3]uint16 //padding
}

type KVMSRegs struct {
	CS, DS, ES, FS, GS, SS  KVMSegment
	TR, LDT                 KVMSegment
	GDT, IDT                KVMDTable
	CR0, CR2, CR3, CR4, CR8 uint64
	Efer                    uint64
	ApicBase                uint64
	InterruptBitmap         [(KVM_NR_INTERRUPTS + 63) / 64]uint64
}

// const but go has no preprocessor directives
var (
	// linux/kvm.h
	KVMIO                      = uintptr(0xAE)
	KVM_GET_API_VERSION        = uintptr(_IO(KVMIO, 0x00))
	KVM_CREATE_VM              = uintptr(_IO(KVMIO, 0x01))
	KVM_GET_VCPU_MMAP_SIZE     = uintptr(_IO(KVMIO, 0x04))
	KVM_CREATE_VCPU            = uintptr(_IO(KVMIO, 0x41))
	KVM_SET_USER_MEMORY_REGION = uintptr(_IOW(KVMIO, 0x46, unsafe.Sizeof(KVMUserspaceMemoryRegion{})))
	KVM_RUN                    = uintptr(_IO(KVMIO, 0x80))
	KVM_GET_REGS               = uintptr(_IOR(KVMIO, 0x81, unsafe.Sizeof(KVMRegs{})))
	KVM_SET_REGS               = uintptr(_IOW(KVMIO, 0x82, unsafe.Sizeof(KVMRegs{})))
	KVM_GET_SREGS              = uintptr(_IOR(KVMIO, 0x83, unsafe.Sizeof(KVMSRegs{})))
	KVM_SET_SREGS              = uintptr(_IOW(KVMIO, 0x84, unsafe.Sizeof(KVMSRegs{})))
)

const (
	KVM_EXIT_UNKNOWN = iota
	KVM_EXIT_EXCEPTION
	KVM_EXIT_IO
	KVM_EXIT_HYPERCALL
	KVM_EXIT_DEBUG
	KVM_EXIT_HLT
	KVM_EXIT_MMIO
	KVM_EXIT_IRQ_WINDOW_OPEN
	KVM_EXIT_SHUTDOWN
	KVM_EXIT_FAIL_ENTRY
	KVM_EXIT_INTR
	KVM_EXIT_SET_TPR
	KVM_EXIT_TPR_ACCESS
	KVM_EXIT_S390_SIEIC
	KVM_EXIT_S390_RESET
	KVM_EXIT_DCR
	KVM_EXIT_NMI
	KVM_EXIT_INTERNAL_ERROR
	KVM_EXIT_OSI
	KVM_EXIT_PAPR_HCALL
	KVM_EXIT_S390_UCONTROL
	KVM_EXIT_WATCHDOG
	KVM_EXIT_S390_TSCH
	KVM_EXIT_EPR
	KVM_EXIT_SYSTEM_EVENT
	KVM_EXIT_S390_STSI
	KVM_EXIT_IOAPIC_EOI
	KVM_EXIT_HYPERV
	KVM_EXIT_ARM_NISV
	KVM_EXIT_X86_RDMSR
	KVM_EXIT_X86_WRMSR
	KVM_EXIT_DIRTY_RING_FULL
	KVM_EXIT_AP_RESET_HOLD
	KVM_EXIT_X86_BUS_LOCK
	KVM_EXIT_XEN
	KVM_EXIT_RISCV_SBI
	KVM_EXIT_RISCV_CSR
	KVM_EXIT_NOTIFY
	KVM_EXIT_LOONGARCH_IOCSR
	KVM_EXIT_MEMORY_FAULT
)

var (
	exitReasonStrings = []string{
		"KVM_EXIT_UNKNOWN",
		"KVM_EXIT_EXCEPTION",
		"KVM_EXIT_IO",
		"KVM_EXIT_HYPERCALL",
		"KVM_EXIT_DEBUG",
		"KVM_EXIT_HLT",
		"KVM_EXIT_MMIO",
		"KVM_EXIT_IRQ_WINDOW_OPEN",
		"KVM_EXIT_SHUTDOWN",
		"KVM_EXIT_FAIL_ENTRY",
		"KVM_EXIT_INTR",
		"KVM_EXIT_SET_TPR",
		"KVM_EXIT_TPR_ACCESS",
		"KVM_EXIT_S390_SIEIC",
		"KVM_EXIT_S390_RESET",
		"KVM_EXIT_DCR",
		"KVM_EXIT_NMI",
		"KVM_EXIT_INTERNAL_ERROR",
		"KVM_EXIT_OSI",
		"KVM_EXIT_PAPR_HCALL",
		"KVM_EXIT_S390_UCONTROL",
		"KVM_EXIT_WATCHDOG",
		"KVM_EXIT_S390_TSCH",
		"KVM_EXIT_EPR",
		"KVM_EXIT_SYSTEM_EVENT",
		"KVM_EXIT_S390_STSI",
		"KVM_EXIT_IOAPIC_EOI",
		"KVM_EXIT_HYPERV",
		"KVM_EXIT_ARM_NISV",
		"KVM_EXIT_X86_RDMSR",
		"KVM_EXIT_X86_WRMSR",
		"KVM_EXIT_DIRTY_RING_FULL",
		"KVM_EXIT_AP_RESET_HOLD",
		"KVM_EXIT_X86_BUS_LOCK",
		"KVM_EXIT_XEN",
		"KVM_EXIT_RISCV_SBI",
		"KVM_EXIT_RISCV_CSR",
		"KVM_EXIT_NOTIFY",
		"KVM_EXIT_LOONGARCH_IOCSR",
		"KVM_EXIT_MEMORY_FAULT",
	}
)

const (
	KVM_EXIT_IO_IN = iota
	KVM_EXIT_IO_OUT
)

type KVMExitIO struct {
	Direction  uint8
	Size       uint8
	Port       uint16
	Count      uint32
	DataOffset uint64
}

func (k KVMExitIO) IsIn() bool {
	return k.Direction == KVM_EXIT_IO_IN
}

func (k KVMExitIO) IsOut() bool {
	return k.Direction == KVM_EXIT_IO_OUT
}

type KVMExitInternalError struct {
	SubError uint32
	NData    uint32
	Data     [16]uint64
}
