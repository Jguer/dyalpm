package dyalpm

import (
	stderrors "errors"
	"unsafe"

	"github.com/Jguer/dyalpm/internal/dyerrors"
	"github.com/Jguer/dyalpm/internal/lib"
	alpmlist "github.com/Jguer/dyalpm/internal/list"
)

// DepMod represents dependency version comparison mode
type DepMod int

const (
	DepModAny DepMod = iota + 1
	DepModEQ
	DepModGE
	DepModLE
	DepModGT
	DepModLT
)

// Dependency represents a package dependency
type Dependency interface {
	GetName() string
	GetVersion() string
	GetMod() DepMod
	ComputeString() string
	Free()
}

// Depend is a value type representation of a dependency for consumer code.
type Depend struct {
	Name        string
	Version     string
	Description string
	NameHash    uint64
	Mod         DepMod
}

// String returns the computed string representation of the dependency.
func (d Depend) String() string {
	if d.Version == "" {
		return d.Name
	}
	modStr := ""
	switch d.Mod {
	case DepModEQ:
		modStr = "="
	case DepModGE:
		modStr = ">="
	case DepModLE:
		modStr = "<="
	case DepModGT:
		modStr = ">"
	case DepModLT:
		modStr = "<"
	}
	return d.Name + modStr + d.Version
}

type dependency struct {
	ptr   uintptr
	owned bool
}

func newDependency(ptr uintptr) *dependency {
	return &dependency{
		ptr:   ptr,
		owned: false,
	}
}

// cDepend mirrors alpm_depend_t.
type cDepend struct {
	Name     uintptr
	Version  uintptr
	Desc     uintptr
	NameHash uint64
	Mod      int32
}

//go:nocheckptr
func (d *dependency) c() *cDepend {
	return (*cDepend)(unsafe.Pointer(d.ptr))
}

func (d *dependency) GetName() string {
	if d.ptr == 0 {
		return ""
	}
	return lib.PtrToString(d.c().Name)
}

func (d *dependency) GetVersion() string {
	if d.ptr == 0 {
		return ""
	}
	return lib.PtrToString(d.c().Version)
}

func (d *dependency) GetMod() DepMod {
	if d.ptr == 0 {
		return DepModAny
	}
	return DepMod(d.c().Mod)
}

func (d *dependency) toDepend() Depend {
	if d.ptr == 0 {
		return Depend{}
	}
	c := d.c()
	return Depend{
		Name:        lib.PtrToString(c.Name),
		Version:     lib.PtrToString(c.Version),
		Description: lib.PtrToString(c.Desc),
		NameHash:    c.NameHash,
		Mod:         DepMod(c.Mod),
	}
}

func (d *dependency) ComputeString() string {
	if d.ptr == 0 {
		return ""
	}
	if lib.AlpmDepComputeString == nil {
		return ""
	}

	r1 := lib.AlpmDepComputeString(d.ptr)
	if r1 == 0 {
		return ""
	}

	// The string returned by alpm_dep_compute_string MUST be freed by the caller.
	res := lib.PtrToString(r1)
	lib.Free(r1)
	return res
}

func (d *dependency) Free() {
	if d.ptr == 0 || !d.owned {
		return
	}
	if lib.AlpmDepFree == nil {
		return
	}
	lib.AlpmDepFree(d.ptr)
	d.ptr = 0
}

// DepFromString creates a dependency from a string
func DepFromString(depstring string) (Dependency, error) {
	if lib.AlpmDepFromString == nil {
		return nil, stderrors.New("missing function: alpm_dep_from_string")
	}

	r1 := lib.AlpmDepFromString(depstring)

	if r1 == 0 {
		return nil, ErrInvalidDependency
	}

	dep := newDependency(r1)
	dep.owned = true // alpm_dep_from_string returns a newly allocated struct
	return dep, nil
}

// DepMissing represents a missing dependency
type DepMissing interface {
	GetTarget() string
	GetDepend() Dependency
	GetCausingPkg() string
	Free()
}

// cDepMissing mirrors alpm_depmissing_t { char *target; alpm_depend_t *depend; char *causingpkg; }.
type cDepMissing struct {
	target     uintptr
	depend     uintptr
	causingpkg uintptr
}

type depMissing struct {
	ptr uintptr
}

func newDepMissing(ptr uintptr) *depMissing {
	return &depMissing{
		ptr: ptr,
	}
}

//go:nocheckptr
func (d *depMissing) c() *cDepMissing {
	return (*cDepMissing)(unsafe.Pointer(d.ptr))
}

func (d *depMissing) GetTarget() string {
	if d.ptr == 0 {
		return ""
	}
	return lib.PtrToString(d.c().target)
}

func (d *depMissing) GetDepend() Dependency {
	if d.ptr == 0 {
		return nil
	}
	return newDependency(d.c().depend)
}

func (d *depMissing) GetCausingPkg() string {
	if d.ptr == 0 {
		return ""
	}
	return lib.PtrToString(d.c().causingpkg)
}

func (d *depMissing) Free() {
	if d.ptr == 0 {
		return
	}
	if lib.AlpmDepmissingFree == nil {
		return
	}
	lib.AlpmDepmissingFree(d.ptr)
	d.ptr = 0
}

// Conflict represents a package conflict
type Conflict interface {
	GetPackage1() string
	GetPackage2() string
	GetReason() Dependency
	Free()
}

// cConflict mirrors alpm_conflict_t { alpm_pkg_t *package1; alpm_pkg_t *package2; alpm_depend_t *reason; }.
type cConflict struct {
	package1 uintptr
	package2 uintptr
	reason   uintptr
}

type conflict struct {
	ptr uintptr
}

func newConflict(ptr uintptr) *conflict {
	return &conflict{
		ptr: ptr,
	}
}

//go:nocheckptr
func (c *conflict) c() *cConflict {
	return (*cConflict)(unsafe.Pointer(c.ptr))
}

func (c *conflict) GetPackage1() string {
	if c.ptr == 0 {
		return ""
	}
	return newPackage(c.c().package1, nil).Name()
}

func (c *conflict) GetPackage2() string {
	if c.ptr == 0 {
		return ""
	}
	return newPackage(c.c().package2, nil).Name()
}

func (c *conflict) GetReason() Dependency {
	if c.ptr == 0 {
		return nil
	}
	return newDependency(c.c().reason)
}

func (c *conflict) Free() {
	if c.ptr == 0 {
		return
	}
	if lib.AlpmConflictFree == nil {
		return
	}
	lib.AlpmConflictFree(c.ptr)
	c.ptr = 0
}

// FileConflictType represents the type of file conflict
type FileConflictType int

const (
	FileConflictTarget     FileConflictType = 1
	FileConflictFilesystem FileConflictType = 2
)

// FileConflict represents a file conflict
type FileConflict interface {
	GetTarget() string
	GetType() FileConflictType
	GetFile() string
	GetCTarget() string
	Free()
}

// cFileConflict mirrors alpm_fileconflict_t { char *target; alpm_fileconflicttype_t type; char *file; char *ctarget; }.
type cFileConflict struct {
	target       uintptr
	conflictType int32
	_            [4]byte // padding to align file pointer
	file         uintptr
	ctarget      uintptr
}

type fileConflict struct {
	ptr uintptr
}

func newFileConflict(ptr uintptr) *fileConflict {
	return &fileConflict{
		ptr: ptr,
	}
}

//go:nocheckptr
func (f *fileConflict) c() *cFileConflict {
	return (*cFileConflict)(unsafe.Pointer(f.ptr))
}

func (f *fileConflict) GetTarget() string {
	if f.ptr == 0 {
		return ""
	}
	return lib.PtrToString(f.c().target)
}

func (f *fileConflict) GetType() FileConflictType {
	if f.ptr == 0 {
		return 0
	}
	return FileConflictType(f.c().conflictType)
}

func (f *fileConflict) GetFile() string {
	if f.ptr == 0 {
		return ""
	}
	return lib.PtrToString(f.c().file)
}

func (f *fileConflict) GetCTarget() string {
	if f.ptr == 0 {
		return ""
	}
	return lib.PtrToString(f.c().ctarget)
}

func (f *fileConflict) Free() {
	if f.ptr == 0 {
		return
	}
	if lib.AlpmFileConflictFree == nil {
		return
	}
	lib.AlpmFileConflictFree(f.ptr)
	f.ptr = 0
}

// Resolution functions

func (h *handle) CheckDeps(pkgs []Package, remPkgs []Package, upgradePkgs []Package, reverseDeps bool) ([]DepMissing, error) {
	if h.ptr == 0 {
		return nil, dyerrors.ErrHandleNull
	}
	if lib.AlpmCheckDeps == nil {
		return nil, stderrors.New("missing function: alpm_checkdeps")
	}

	var pkgList, remPkgList, upgradePkgList *alpmlist.List
	for _, p := range pkgs {
		pkgImpl, ok := p.(*package_)
		if !ok {
			return nil, ErrInvalidPackage
		}
		pkgList = alpmlist.Add(pkgList, pkgImpl.ptr)
	}
	defer pkgList.Free()

	for _, p := range remPkgs {
		pkgImpl, ok := p.(*package_)
		if !ok {
			return nil, ErrInvalidPackage
		}
		remPkgList = alpmlist.Add(remPkgList, pkgImpl.ptr)
	}
	defer remPkgList.Free()

	for _, p := range upgradePkgs {
		pkgImpl, ok := p.(*package_)
		if !ok {
			return nil, ErrInvalidPackage
		}
		upgradePkgList = alpmlist.Add(upgradePkgList, pkgImpl.ptr)
	}
	defer upgradePkgList.Free()

	rev := int32(0)
	if reverseDeps {
		rev = 1
	}
	r1 := lib.AlpmCheckDeps(h.ptr, pkgList.Ptr(), remPkgList.Ptr(), upgradePkgList.Ptr(), rev)
	if r1 == 0 {
		return []DepMissing{}, nil
	}

	resList := alpmlist.NewList(r1)
	defer resList.Free()

	var missings []DepMissing
	for item := resList; item != nil && item.Ptr() != 0; item = item.Next() {
		ptr := item.Data()
		if ptr != 0 {
			missings = append(missings, newDepMissing(ptr))
		}
	}

	return missings, nil
}

func (h *handle) CheckConflicts(pkgs []Package) ([]Conflict, error) {
	if h.ptr == 0 {
		return nil, dyerrors.ErrHandleNull
	}
	if lib.AlpmCheckConflicts == nil {
		return nil, stderrors.New("missing function: alpm_checkconflicts")
	}

	var pkgList *alpmlist.List
	for _, p := range pkgs {
		pkgImpl, ok := p.(*package_)
		if !ok {
			return nil, ErrInvalidPackage
		}
		pkgList = alpmlist.Add(pkgList, pkgImpl.ptr)
	}
	defer pkgList.Free()

	r1 := lib.AlpmCheckConflicts(h.ptr, pkgList.Ptr())
	if r1 == 0 {
		return []Conflict{}, nil
	}

	resList := alpmlist.NewList(r1)
	defer resList.Free()

	var conflicts []Conflict
	for item := resList; item != nil && item.Ptr() != 0; item = item.Next() {
		ptr := item.Data()
		if ptr != 0 {
			conflicts = append(conflicts, newConflict(ptr))
		}
	}

	return conflicts, nil
}

// FindSatisfier finds a package that satisfies a dependency in a list of packages
func FindSatisfier(pkgs []Package, depstring string) Package {
	if lib.AlpmFindSatisfier == nil {
		return nil
	}

	var pkgList *alpmlist.List
	var h *handle
	for _, p := range pkgs {
		pkgImpl, ok := p.(*package_)
		if ok {
			pkgList = alpmlist.Add(pkgList, pkgImpl.ptr)
			if h == nil {
				h = pkgImpl.handle
			}
		}
	}
	defer pkgList.Free()

	r1 := lib.AlpmFindSatisfier(pkgList.Ptr(), depstring)

	if r1 == 0 {
		return nil
	}

	return newPackage(r1, h)
}

func (h *handle) FindDBSatisfier(dbs []Database, depstring string) Package {
	if h.ptr == 0 {
		return nil
	}
	if lib.AlpmFindDBSatisfier == nil {
		return nil
	}

	var dbList *alpmlist.List
	for _, db := range dbs {
		dbImpl, ok := db.(*database)
		if ok {
			dbList = alpmlist.Add(dbList, dbImpl.ptr)
		}
	}
	defer dbList.Free()

	r1 := lib.AlpmFindDBSatisfier(h.ptr, dbList.Ptr(), depstring)

	if r1 == 0 {
		return nil
	}

	return newPackage(r1, h)
}
