OS_TYPE=$(patsubst CYGWIN%,Cygwin,$(shell uname))
HOST_CPU=$(shell uname -m)

Z3_VERS=4.8.9
Z3_URL_PREFIX=https://github.com/Z3Prover/z3/releases/download/z3-$(Z3_VERS)

ifeq ($(OS_TYPE),Linux)
ifeq ($(HOST_CPU),aarch64)
    # Z3 publishes no Linux arm64 binary of this version: build it from the
    # tagged source, so that both Linux platforms carry the same Z3 version.
    Z3_FROM_SOURCE=1
else
    Z3_BASE_NAME=z3-${Z3_VERS}-x64-ubuntu-16.04
endif
	Z3_EXEC=z3
endif
ifeq ($(OS_TYPE),Darwin)
    Z3_BASE_NAME=z3-${Z3_VERS}-x64-osx-10.14.6
	Z3_EXEC=z3
endif
ifeq ($(OS_TYPE),Cygwin)
    Z3_BASE_NAME=z3-${Z3_VERS}-x86-win
	Z3_EXEC=z3.exe
endif

all: z3

ifeq ($(Z3_FROM_SOURCE),1)

Z3_SRC_NAME=z3-z3-$(Z3_VERS)
Z3_SRC_URL=https://github.com/Z3Prover/z3/archive/refs/tags/z3-$(Z3_VERS).tar.gz

$(Z3_SRC_NAME).tar.gz:
	wget --progress=dot:giga -O $@ $(Z3_SRC_URL)

$(Z3_SRC_NAME): $(Z3_SRC_NAME).tar.gz
	rm -rf $@
	tar -xzf $<

z3: $(Z3_SRC_NAME)
	cd $< && python3 scripts/mk_make.py --staticbin
	$(MAKE) -C $</build -j$$(nproc) z3
	cp -f $</build/z3 $@
	chmod ugo+x $@

clean:
	rm -rf z3 $(Z3_SRC_NAME) $(Z3_SRC_NAME).tar.gz

else

$(Z3_BASE_NAME).zip:
	wget --progress=dot:giga $(Z3_URL_PREFIX)/$@

$(Z3_BASE_NAME): $(Z3_BASE_NAME).zip
	rm -rf $@
	unzip $<

z3: $(Z3_BASE_NAME)
	cp -f $</bin/$(Z3_EXEC) $@
	chmod ugo+x $@

clean:
	rm -rf z3 $(Z3_BASE_NAME) $(Z3_BASE_NAME).zip

endif

.PHONY: all clean
