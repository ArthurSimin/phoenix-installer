package source

import "github.com/ArthurSimin/phoenix-installer/internal/model"

const (
	supportedVersion = "0.1.0.2498"
	latestVersion    = "2.0.2"
)

func distro(platform, arch, version, origin string) model.Build {
	return model.Build{
		OS:      osFor(platform),
		Arch:    arch,
		Version: version,
		URL:     "https://development.dl2.discordapp.net/distro/phoenix/development/" + platform + "/" + arch + "/" + packageVersion(version) + "/full.distro",
		Kind:    model.DistroTar,
		Origin:  origin,
	}
}

func osFor(platform string) model.OS {
	switch platform {
	case "win":
		return model.Windows
	case "osx":
		return model.Darwin
	default:
		return model.Linux
	}
}

func packageVersion(app string) string {
	if app == supportedVersion {
		return "2.0.1"
	}
	return app
}

// Pinned2498 is the build Sunbird currently supports, frozen in the binary so
// a dead manifest endpoint cannot stop an install.
func Pinned2498() map[string]model.Build {
	builds := []model.Build{
		withSum(distro("linux", "x64", supportedVersion, "pin-2498"), 349559900, "1c12ce8e1bc7c5b6a90bcc2de2cf85f51de03947c76538f117e437ce8fa523d7"),
		withSum(distro("linux", "arm64", supportedVersion, "pin-2498"), 333262964, "466a3781634ec3bce500a48c5858321433b55983c0076705751013c4d832cc74"),
		withSum(distro("win", "x64", supportedVersion, "pin-2498"), 230508740, "b059a27c8e245642946211e5d485df316e1b1e0dbb448ed145083e64baaab67a"),
		withSum(distro("win", "arm64", supportedVersion, "pin-2498"), 214619611, "2978eda4d6492d249e2dc701496cd706f685f72862fac44b800d258f881857ac"),
		withSum(distro("osx", "arm64", supportedVersion, "pin-2498"), 305177561, "9eedabc4959cf41cc281524b5a906c52bee933d2159b320d5a0cd7a38591a982"),
		withSum(distro("osx", "x64", supportedVersion, "pin-2498"), 334514986, "242e19255d09481ffba82ea1ad6a69cddedbbed03d20f00e8ee74875769afb12"),
	}
	return byKey(builds)
}

// Pinned202 is the current official build, archived but not supported by
// Sunbird yet. It is only offered with --force-newer.
func Pinned202() map[string]model.Build {
	builds := []model.Build{
		withSum(distro("linux", "x64", latestVersion, "archive-2.0.2"), 349543855, "5689e6479bdccb547030349b3475df98b37b9874ed751b6d927ea683888ff084"),
		withSum(distro("linux", "arm64", latestVersion, "archive-2.0.2"), 333238272, "86d0af33f9defaaae2e30450b5edc7518e26c1c74f3fedf28d051ff59846c403"),
		withSum(distro("win", "x64", latestVersion, "archive-2.0.2"), 230492312, "5e37b189f0290783831ff1149c9df2f5543bc94b823ce3e631ce8b250838dec4"),
		withSum(distro("win", "arm64", latestVersion, "archive-2.0.2"), 214568064, "47347a6206f5fe088823fc123862f4045f56420c1d66d975537b34fc69991a2d"),
		withSum(distro("osx", "arm64", latestVersion, "archive-2.0.2"), 305175912, "7b5393f810fe209790514d6ed7881895613e7409e94375abe07ee8a57ea9d233"),
		withSum(distro("osx", "x64", latestVersion, "archive-2.0.2"), 334555863, "cd1d59bf66b9459b184e17b5bebc3382a0378b40852b6a2c301615744be8f2f4"),
	}
	return byKey(builds)
}

// Mirrors are the emergency artifacts. The Linux x64 AppImage was verified as
// 0.1.0.2383; the rest carry no trustworthy version label and are sniffed
// after download.
func Mirrors() map[string]model.Build {
	builds := []model.Build{
		{
			OS: model.Linux, Arch: "x64", Version: "0.1.0.2383",
			URL:    "https://dl.redeem.saarland/desktop/gef01fa9/linux-x64.AppImage",
			SHA256: "7e7680a32883220320924fa1b086624b41de2303f8e218d21f86723fc916d359",
			Size:   391023096, Kind: model.AppImage, Origin: "redeem-mirror",
		},
		{
			OS: model.Linux, Arch: "arm64",
			URL:    "https://dl.redeem.saarland/desktop/gb71ec80/linux-arm64.AppImage",
			SHA256: "c962cbddc1904f73245cb2223621b4421e281ad68d571da93a69e63debea225e",
			Size:   375233032, Kind: model.AppImage, Origin: "redeem-mirror",
		},
		{
			OS: model.Windows, Arch: "x64",
			URL:    "https://dl.redeem.saarland/desktop/gef01fa9/windows-x64-setup.exe",
			SHA256: "8765fe3c1d44fa799063a2567d0f2209de42be78e48563ac92ed56d8b47ee62b",
			Size:   224055456, Kind: model.WindowsSetup, Origin: "redeem-mirror",
		},
		{
			OS: model.Darwin, Arch: "arm64",
			URL:    "https://dl.redeem.saarland/desktop/gd033504/macos-arm64.zip",
			SHA256: "0636d39d28746941e7a8f92e931888370d81e48a426f02cb155fe2bcba79ffee",
			Size:   358026017, Kind: model.MacZip, Origin: "redeem-mirror",
		},
		{
			OS: model.Darwin, Arch: "x64",
			URL:    "https://dl.redeem.saarland/desktop/gd033504/macos-x64.zip",
			SHA256: "fb9a8a9e15865905d78ae88c422158e76a853c5fd6a48366af86dca95fcbf936",
			Size:   396274482, Kind: model.MacZip, Origin: "redeem-mirror",
		},
	}
	return byKey(builds)
}

func withSum(b model.Build, size int64, sum string) model.Build {
	b.Size = size
	b.SHA256 = sum
	return b
}

func byKey(builds []model.Build) map[string]model.Build {
	out := make(map[string]model.Build, len(builds))
	for _, b := range builds {
		out[b.Key()] = b
	}
	return out
}
