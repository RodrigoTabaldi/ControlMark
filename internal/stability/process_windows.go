//go:build windows

package stability

import (
	"context"
	"fmt"
	"golang.org/x/sys/windows"
	"path/filepath"
	"time"
	"unsafe"
)

type worker struct {
	job, process windows.Handle
	pid          uint32
}

func startWorker(ctx context.Context, path string, args []string) (*worker, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("caminho do subprocesso deve ser absoluto")
	}
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		windows.CloseHandle(job)
		return nil, err
	}
	app, err := windows.UTF16PtrFromString(path)
	if err != nil {
		windows.CloseHandle(job)
		return nil, err
	}
	line, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{path}, args...)))
	if err != nil {
		windows.CloseHandle(job)
		return nil, err
	}
	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		windows.CloseHandle(job)
		return nil, err
	}
	defer attrs.Delete()
	const procThreadAttributeJobList = 0x0002000d
	if err = attrs.Update(procThreadAttributeJobList, unsafe.Pointer(&job), unsafe.Sizeof(job)); err != nil {
		windows.CloseHandle(job)
		return nil, fmt.Errorf("atributo de job: %w", err)
	}
	var si windows.StartupInfoEx
	si.Cb = uint32(unsafe.Sizeof(si))
	si.ProcThreadAttributeList = attrs.List()
	var pi windows.ProcessInformation
	err = windows.CreateProcess(app, line, nil, nil, false, windows.CREATE_SUSPENDED|windows.CREATE_NO_WINDOW|windows.EXTENDED_STARTUPINFO_PRESENT, nil, nil, &si.StartupInfo, &pi)
	if err != nil {
		windows.CloseHandle(job)
		return nil, err
	}
	defer windows.CloseHandle(pi.Thread)
	fail := func(e error) (*worker, error) {
		_ = windows.TerminateProcess(pi.Process, 1)
		_ = windows.CloseHandle(pi.Process)
		_ = windows.CloseHandle(job)
		return nil, e
	}
	var member int32
	isInJob := windows.NewLazySystemDLL("kernel32.dll").NewProc("IsProcessInJob")
	ok, _, callErr := isInJob.Call(uintptr(pi.Process), uintptr(job), uintptr(unsafe.Pointer(&member)))
	if ok == 0 || member == 0 {
		return fail(fmt.Errorf("isolamento do subprocesso não confirmado: %v", callErr))
	}
	if err = ctx.Err(); err != nil {
		return fail(err)
	}
	if _, err = windows.ResumeThread(pi.Thread); err != nil {
		return fail(fmt.Errorf("retomada do subprocesso: %w", err))
	}
	return &worker{job: job, process: pi.Process, pid: pi.ProcessId}, nil
}

type jobAccounting struct {
	TotalUserTime, TotalKernelTime, ThisPeriodUserTime, ThisPeriodKernelTime       int64
	TotalPageFaultCount, TotalProcesses, ActiveProcesses, TotalTerminatedProcesses uint32
}

func (w *worker) activeProcesses() (uint32, error) {
	var v jobAccounting
	err := windows.QueryInformationJobObject(w.job, windows.JobObjectBasicAccountingInformation, uintptr(unsafe.Pointer(&v)), uint32(unsafe.Sizeof(v)), nil)
	if err != nil {
		return 0, fmt.Errorf("consulta do job: %w", err)
	}
	return v.ActiveProcesses, nil
}
func (w *worker) waitEmpty(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		n, err := w.activeProcesses()
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("job mantém %d processo(s) ativo(s)", n)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
func (w *worker) Close() { _ = windows.CloseHandle(w.job); _ = windows.CloseHandle(w.process) }
func (w *worker) Wait(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			if e := windows.TerminateJobObject(w.job, 1); e != nil {
				return fmt.Errorf("falha ao interromper carga: %w", e)
			}
			status, waitErr := windows.WaitForSingleObject(w.process, 3000)
			if waitErr != nil || status != windows.WAIT_OBJECT_0 {
				return fmt.Errorf("subprocesso não confirmou encerramento: status %d: %v", status, waitErr)
			}
			if waitErr = w.waitEmpty(3 * time.Second); waitErr != nil {
				return fmt.Errorf("encerramento do job não confirmado: %w", waitErr)
			}
			return err
		}
		status, err := windows.WaitForSingleObject(w.process, 100)
		if err != nil {
			return err
		}
		if status == uint32(windows.WAIT_TIMEOUT) {
			continue
		}
		if status != windows.WAIT_OBJECT_0 {
			return fmt.Errorf("espera do subprocesso: %d", status)
		}
		var code uint32
		if err = windows.GetExitCodeProcess(w.process, &code); err != nil {
			return err
		}
		if code != 0 {
			return fmt.Errorf("subprocesso encerrou com código %d", code)
		}
		if err := w.waitEmpty(500 * time.Millisecond); err != nil {
			if stopErr := windows.TerminateJobObject(w.job, 1); stopErr != nil {
				return fmt.Errorf("falha ao interromper job: %w", stopErr)
			}
			if stopErr := w.waitEmpty(3 * time.Second); stopErr != nil {
				return fmt.Errorf("encerramento do job não confirmado: %w", stopErr)
			}
			return fmt.Errorf("job não esvaziou após o processo principal: %w", err)
		}
		return nil
	}
}
