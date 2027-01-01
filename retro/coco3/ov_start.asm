; 3-byte overlay entry stub linked at $4000 for each 24KB CoCo 3 MMU overlay
        IMPORT  _ov_entry
        SECTION start
        JMP     _ov_entry
        ENDSECTION
