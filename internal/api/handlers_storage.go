package api

import (
	"context"
	"errors"
	"net/http"
	"os/user"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/helper"
	"github.com/KOPElan/mingyue/internal/platform"
)

type StorageDisksOutput struct {
	Body struct {
		DiskFeatureEnabled bool                   `json:"disk_feature_enabled"`
		HelperReachable    bool                   `json:"helper_reachable"`
		CurrentOSUser      string                 `json:"current_os_user"`
		Devices            []platform.BlockDevice `json:"devices"`
		Mounts             []platform.MountInfo   `json:"mounts"`
	}
}

type StorageMountInput struct {
	Body helper.DiskMountParams
}

type StorageUmountInput struct {
	Body helper.DiskUmountParams
}

type StorageDeviceQueryInput struct {
	Device string `query:"device" required:"true" doc:"物理块设备路径，例如 /dev/sda 或 /dev/nvme0n1"`
}

type StorageSmartOutput struct {
	Body helper.SmartInfo
}

type StoragePowerOutput struct {
	Body helper.DiskPowerInfo
}

type StoragePowerSetInput struct {
	Body helper.DiskPowerSetParams
}

type StorageSambaOutput struct {
	Body struct {
		Enabled         bool                `json:"enabled"`
		HelperReachable bool                `json:"helper_reachable"`
		ServiceActive   bool                `json:"service_active"`
		IncludeExternal bool                `json:"include_external"`
		ManageExternal  bool                `json:"manage_external"`
		Shares          []helper.SambaShare `json:"shares"`
		Users           []helper.SambaUser  `json:"users"`
		ErrorMessage    string              `json:"error_message,omitempty"`
	}
}

type StorageSambaShareInput struct {
	Body helper.SambaShare
}

type StorageSambaShareOutput struct {
	Body helper.SambaShare
}

type StorageNamePathInput struct {
	Name       string `path:"name"`
	SourceFile string `query:"source_file" required:"false"`
	Path       string `query:"path" required:"false"`
	Hosts      string `query:"hosts" required:"false"`
}

type StorageSambaUserInput struct {
	Body helper.SambaUserUpsertParams
}

type StorageUsernamePathInput struct {
	Username string `path:"username"`
}

type StorageNFSOutput struct {
	Body struct {
		Enabled         bool               `json:"enabled"`
		HelperReachable bool               `json:"helper_reachable"`
		ServiceActive   bool               `json:"service_active"`
		IncludeExternal bool               `json:"include_external"`
		ManageExternal  bool               `json:"manage_external"`
		Exports         []helper.NFSExport `json:"exports"`
		ErrorMessage    string             `json:"error_message,omitempty"`
	}
}

type StorageNFSExportInput struct {
	Body struct {
		helper.NFSExport
		OriginalPath  string `json:"original_path,omitempty"`
		OriginalHosts string `json:"original_hosts,omitempty"`
	}
}

type StorageNFSExportOutput struct {
	Body helper.NFSExport
}

func (s *Server) registerStorageRoutes() {
	// ── 1. Disks, Mounts, SMART & Power ───────────────────────────────────────
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getStorageDisks",
		Method:      http.MethodGet,
		Path:        "/api/v1/storage/disks",
		Summary:     "获取宿主机块设备拓扑与当前挂载点（只读免特权，写入需开启 disk 模块）",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, _ *struct{}) (*StorageDisksOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		devs, _ := platform.ListBlockDevices(ctx)
		if devs == nil {
			devs = []platform.BlockDevice{}
		}
		mounts, _ := platform.ListActiveMounts(ctx, "/etc/fstab")
		if mounts == nil {
			mounts = []platform.MountInfo{}
		}

		osUser := ""
		if u, err := user.Current(); err == nil && u != nil {
			osUser = u.Username
		}

		out := &StorageDisksOutput{}
		out.Body.DiskFeatureEnabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "disk")
		out.Body.HelperReachable = s.isHelperAlive(ctx)
		out.Body.CurrentOSUser = osUser
		out.Body.Devices = devs
		out.Body.Mounts = mounts
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "mountStorage",
		Method:      http.MethodPost,
		Path:        "/api/v1/storage/mounts",
		Summary:     "挂载本地磁盘、CIFS 或 NFS 共享（可选写入 /etc/fstab 隔离托管块）",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StorageMountInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var res map[string]any
		if err := s.deps.HelperClient.Call(ctx, u.Username, "disk.mount", in.Body, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "umountStorage",
		Method:      http.MethodPost,
		Path:        "/api/v1/storage/umount",
		Summary:     "安全卸载挂载点（可选从 /etc/fstab 托管块移除）",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StorageUmountInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var res map[string]any
		if err := s.deps.HelperClient.Call(ctx, u.Username, "disk.umount", in.Body, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getDiskSmart",
		Method:      http.MethodGet,
		Path:        "/api/v1/storage/smart",
		Summary:     "通过特权 Helper 读取物理磁盘 SMART 健康信息",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StorageDeviceQueryInput) (*StorageSmartOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var info helper.SmartInfo
		if err := s.deps.HelperClient.Call(ctx, u.Username, "disk.smart", helper.DiskDeviceParams{Device: in.Device}, &info); err != nil {
			return nil, mapHelperErr(err)
		}
		return &StorageSmartOutput{Body: info}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getDiskPower",
		Method:      http.MethodGet,
		Path:        "/api/v1/storage/power",
		Summary:     "查询物理磁盘当前电源状态 (hdparm)",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StorageDeviceQueryInput) (*StoragePowerOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var info helper.DiskPowerInfo
		if err := s.deps.HelperClient.Call(ctx, u.Username, "disk.power.get", helper.DiskDeviceParams{Device: in.Device}, &info); err != nil {
			return nil, mapHelperErr(err)
		}
		return &StoragePowerOutput{Body: info}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "setDiskPower",
		Method:      http.MethodPost,
		Path:        "/api/v1/storage/power",
		Summary:     "下发磁盘待机或睡眠控制指令 (hdparm)",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StoragePowerSetInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var res map[string]any
		if err := s.deps.HelperClient.Call(ctx, u.Username, "disk.power.set", in.Body, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	// ── 2. Samba Shares & Users ───────────────────────────────────────────────
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getSambaStatus",
		Method:      http.MethodGet,
		Path:        "/api/v1/storage/samba",
		Summary:     "获取 Samba 共享目录、服务状态与 Samba 账号列表",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, _ *struct{}) (*StorageSambaOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		out := &StorageSambaOutput{}
		out.Body.Enabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "samba")
		out.Body.Shares = []helper.SambaShare{}
		out.Body.Users = []helper.SambaUser{}
		appCfg, _ := s.deps.Store.GetAppSettings(ctx, s.defaultAnydropDir())
		out.Body.IncludeExternal = appCfg.SharesIncludeExternal
		out.Body.ManageExternal = appCfg.SharesManageExternal
		if !out.Body.Enabled {
			return out, nil
		}
		if s.deps.HelperClient == nil {
			out.Body.ErrorMessage = "特权 Helper 客户端未配置"
			return out, nil
		}
		var res helper.SambaListResult
		if err := s.deps.HelperClient.Call(ctx, u.Username, "samba.list", helper.ShareListParams{IncludeExternal: appCfg.SharesIncludeExternal}, &res); err != nil {
			var rpcErr *helper.RPCError
			if errors.As(err, &rpcErr) {
				out.Body.HelperReachable = true
				out.Body.ErrorMessage = rpcErr.Message
				return out, nil
			}
			out.Body.ErrorMessage = "特权 Helper 连接失败: " + err.Error()
			return out, nil
		}
		out.Body.HelperReachable = true
		out.Body.ServiceActive = res.ServiceActive
		out.Body.Shares = res.Shares
		out.Body.Users = res.Users
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "upsertSambaShare",
		Method:      http.MethodPost,
		Path:        "/api/v1/storage/samba/shares",
		Summary:     "新增或更新 Samba 共享并自动 testparm 校验热重载",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StorageSambaShareInput) (*StorageSambaShareOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		appCfg, _ := s.deps.Store.GetAppSettings(ctx, s.defaultAnydropDir())
		var saved helper.SambaShare
		if err := s.deps.HelperClient.Call(ctx, u.Username, "samba.upsert", helper.SambaUpsertParams{
			SambaShare:    in.Body,
			AllowExternal: appCfg.SharesManageExternal,
		}, &saved); err != nil {
			return nil, mapHelperErr(err)
		}
		return &StorageSambaShareOutput{Body: saved}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteSambaShare",
		Method:      http.MethodDelete,
		Path:        "/api/v1/storage/samba/shares/{name}",
		Summary:     "删除指定 Samba 共享并热重载 smbd",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StorageNamePathInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		appCfg, _ := s.deps.Store.GetAppSettings(ctx, s.defaultAnydropDir())
		var res map[string]any
		if err := s.deps.HelperClient.Call(ctx, u.Username, "samba.delete", helper.ShareDeleteParams{
			Name:          in.Name,
			AllowExternal: appCfg.SharesManageExternal,
			SourceFile:    in.SourceFile,
		}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "upsertSambaUser",
		Method:      http.MethodPost,
		Path:        "/api/v1/storage/samba/users",
		Summary:     "创建或重置 Samba 独立访问账号密码（自动补建 nologin 系统用户）",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StorageSambaUserInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var res map[string]any
		if err := s.deps.HelperClient.Call(ctx, u.Username, "samba.user.upsert", in.Body, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteSambaUser",
		Method:      http.MethodDelete,
		Path:        "/api/v1/storage/samba/users/{username}",
		Summary:     "移除 Samba 访问账号",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StorageUsernamePathInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var res map[string]any
		if err := s.deps.HelperClient.Call(ctx, u.Username, "samba.user.delete", helper.NameOnlyParams{Name: in.Username}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	// ── 3. NFS Exports ────────────────────────────────────────────────────────
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getNFSStatus",
		Method:      http.MethodGet,
		Path:        "/api/v1/storage/nfs",
		Summary:     "获取 NFS 导出列表与服务运行状态",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, _ *struct{}) (*StorageNFSOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		out := &StorageNFSOutput{}
		out.Body.Enabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "nfs")
		out.Body.Exports = []helper.NFSExport{}
		appCfg, _ := s.deps.Store.GetAppSettings(ctx, s.defaultAnydropDir())
		out.Body.IncludeExternal = appCfg.SharesIncludeExternal
		out.Body.ManageExternal = appCfg.SharesManageExternal
		if !out.Body.Enabled {
			return out, nil
		}
		if s.deps.HelperClient == nil {
			out.Body.ErrorMessage = "特权 Helper 客户端未配置"
			return out, nil
		}
		var res helper.NFSListResult
		if err := s.deps.HelperClient.Call(ctx, u.Username, "nfs.list", helper.ShareListParams{IncludeExternal: appCfg.SharesIncludeExternal}, &res); err != nil {
			var rpcErr *helper.RPCError
			if errors.As(err, &rpcErr) {
				out.Body.HelperReachable = true
				out.Body.ErrorMessage = rpcErr.Message
				return out, nil
			}
			out.Body.ErrorMessage = "特权 Helper 连接失败: " + err.Error()
			return out, nil
		}
		out.Body.HelperReachable = true
		out.Body.ServiceActive = res.ServiceActive
		out.Body.Exports = res.Exports
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "upsertNFSExport",
		Method:      http.MethodPost,
		Path:        "/api/v1/storage/nfs/exports",
		Summary:     "新增或更新 NFS 导出并执行 exportfs -ra 热重载",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StorageNFSExportInput) (*StorageNFSExportOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		appCfg, _ := s.deps.Store.GetAppSettings(ctx, s.defaultAnydropDir())
		var saved helper.NFSExport
		if err := s.deps.HelperClient.Call(ctx, u.Username, "nfs.upsert", helper.NFSUpsertParams{
			NFSExport:     in.Body.NFSExport,
			AllowExternal: appCfg.SharesManageExternal,
			OriginalPath:  in.Body.OriginalPath,
			OriginalHosts: in.Body.OriginalHosts,
		}, &saved); err != nil {
			return nil, mapHelperErr(err)
		}
		return &StorageNFSExportOutput{Body: saved}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteNFSExport",
		Method:      http.MethodDelete,
		Path:        "/api/v1/storage/nfs/exports/{name}",
		Summary:     "删除指定 NFS 导出并执行 exportfs -ra 热重载",
		Tags:        []string{"Storage"},
	}, func(ctx context.Context, in *StorageNamePathInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		appCfg, _ := s.deps.Store.GetAppSettings(ctx, s.defaultAnydropDir())
		var res map[string]any
		if err := s.deps.HelperClient.Call(ctx, u.Username, "nfs.delete", helper.ShareDeleteParams{
			Name:          in.Name,
			AllowExternal: appCfg.SharesManageExternal,
			SourceFile:    in.SourceFile,
			Path:          in.Path,
			Hosts:         in.Hosts,
		}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})
}

func (s *Server) isHelperAlive(ctx context.Context) bool {
	if s.deps.HelperClient == nil {
		return false
	}
	pingCtx, cancel := context.WithTimeout(ctx, 1000*time.Millisecond)
	defer cancel()
	ping, err := s.deps.HelperClient.Ping(pingCtx)
	return err == nil && ping != nil && ping.Alive
}
