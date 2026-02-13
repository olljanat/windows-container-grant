# Windows Container Grant
Minimal command line tool which grants access to folder for `ContainerUser` and `ContainerAdministrator`

Usage:
```shell
windows-container-grant.exe -folder c:\path\to
```

## TODO
Currently this tool uses [GrantVmGroupAccess](https://github.com/microsoft/hcsshim/blob/6dea86cdce2aea3150f247c3626896945adaf6d4/internal/security/grantvmgroupaccess.go#L73-L79) function from https://github.com/microsoft/hcsshim which is part of their internal package. Right solution would be to contribute to that project and make it available as public package which also takes `accessMaskDesiredPermission` as parameter.
